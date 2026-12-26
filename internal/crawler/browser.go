package crawler

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"sync"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const (
	renderTimeout    = 45 * time.Second
	startTimeout     = 20 * time.Second
	maxRenderedPages = 40
	readPageScript   = `({url: location.href, html: document.documentElement.outerHTML})`
	idlePageScript   = `new Promise((done) => requestIdleCallback(() => done(), {timeout: 10000}))`
)

//go:embed next_page.js
var nextPageScript string

type renderedPage struct {
	URL  string `json:"url"`
	HTML string `json:"html"`
}

type Browser struct {
	client  *Client
	mu      sync.Mutex
	ctx     context.Context
	stop    context.CancelFunc
	proxy   *guardProxy
	stopped bool
}

func (c *Client) NewBrowser() *Browser {
	if c.browserPath == "" {
		return nil
	}
	return &Browser{client: c}
}

func (b *Browser) Close() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stopped = true
	b.shutdown()
}

func (b *Browser) Fetch(ctx context.Context, address *url.URL) (*Page, error) {
	var result *Page
	err := b.Browse(ctx, address, func(found *Page) (bool, error) {
		result = found
		return false, nil
	})
	return result, err
}

func (b *Browser) Browse(ctx context.Context, address *url.URL, visit func(*Page) (more bool, err error)) error {
	if err := b.client.checkRobots(ctx, address); err != nil {
		return err
	}
	if err := b.client.pace.wait(ctx, address.Host); err != nil {
		return err
	}
	tab, closeTab, err := b.openTab(ctx)
	if err != nil {
		return err
	}
	defer closeTab()

	traffic := newActivity()
	if err := chromedp.Listen(tab, traffic.observe); err != nil {
		return err
	}
	go dismissDialogs(tab)

	if err := b.navigate(tab, address, traffic); err != nil {
		return err
	}
	for number := 1; ; number++ {
		found, err := b.read(tab, address)
		if err != nil {
			return err
		}
		more, err := visit(found)
		if err != nil || !more || number == maxRenderedPages {
			return err
		}
		if err := b.client.pace.wait(ctx, address.Host); err != nil {
			return err
		}
		if err := b.nextPage(tab, number, traffic); err != nil {
			return describeBrowserError(address, err)
		}
	}
}

func (b *Browser) navigate(tab context.Context, address *url.URL, traffic *activity) error {
	limited, cancel := context.WithTimeout(tab, renderTimeout)
	defer cancel()

	response, err := chromedp.Run(limited, chromedp.NavigateResponse(address.String()))
	if err != nil {
		return describeBrowserError(address, err)
	}
	if response != nil {
		if err := checkStatus(int(response.Status), address.Hostname(), nil); err != nil {
			return err
		}
	}
	return settle(limited, traffic)
}

func settle(tab context.Context, traffic *activity) error {
	if err := traffic.wait(tab); err != nil {
		return err
	}
	if err := chromedp.Do(tab, chromedp.Evaluate[chromedp.Void](idlePageScript, chromedp.EvalAwaitPromise)); err != nil {
		return err
	}
	return traffic.wait(tab)
}

func (b *Browser) read(tab context.Context, address *url.URL) (*Page, error) {
	limited, cancel := context.WithTimeout(tab, renderTimeout)
	defer cancel()

	content, err := chromedp.Run(limited, chromedp.Evaluate[renderedPage](readPageScript))
	if err != nil {
		return nil, describeBrowserError(address, err)
	}
	if int64(len(content.HTML)) > b.client.maxPageSize {
		return nil, errPageTooLarge
	}
	location, err := ParseURL(content.URL)
	if err != nil {
		return nil, err
	}
	if reason := challengeReason(content.HTML); reason != "" {
		return nil, &BlockedError{Host: location.Hostname(), Reason: reason}
	}
	return &Page{URL: location, Body: content.HTML}, nil
}

func (b *Browser) nextPage(tab context.Context, number int, traffic *activity) error {
	limited, cancel := context.WithTimeout(tab, renderTimeout)
	defer cancel()

	if err := chromedp.Do(limited, chromedp.Evaluate[chromedp.Void](fmt.Sprintf("(%s)(%d)", nextPageScript, number))); err != nil {
		return err
	}
	return traffic.wait(limited)
}

func (b *Browser) openTab(ctx context.Context) (context.Context, func(), error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.stopped {
		return nil, nil, errors.New("the browser is closed")
	}
	if b.ctx == nil || b.ctx.Err() != nil {
		if err := b.start(); err != nil {
			slog.Error("browser did not start", "error", err)
			return nil, nil, errors.New("the browser could not be started")
		}
	}
	tab, closeTab := chromedp.NewContext(b.ctx)
	release := context.AfterFunc(ctx, closeTab)
	return tab, func() {
		release()
		closeTab()
	}, nil
}

func (b *Browser) start() error {
	b.shutdown()
	proxy, err := startProxy()
	if err != nil {
		return err
	}
	b.proxy = proxy

	options := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(b.client.browserPath),
		chromedp.NoInheritEnv,
		chromedp.ProxyServer("http://"+proxy.address),
		chromedp.Flag("proxy-bypass-list", "<-loopback>"),
		chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
		chromedp.Flag("blink-settings", "imagesEnabled=false"),
		chromedp.Flag("no-sandbox", !b.client.browserSandbox),
		chromedp.UserAgent(b.client.userAgent()),
	)
	allocator, stopAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	ctx, stopBrowser := chromedp.NewContext(allocator)
	b.ctx = ctx
	b.stop = func() {
		stopBrowser()
		stopAllocator()
	}

	timer := time.AfterFunc(startTimeout, b.stop)
	defer timer.Stop()
	if err := chromedp.Do(ctx); err != nil {
		b.shutdown()
		return err
	}
	_, err = chromedp.CallBrowser(ctx, browser.SetDownloadBehavior, browser.SetDownloadBehaviorParams{
		Behavior: browser.SetDownloadBehaviorBehaviorDeny,
	})
	if err != nil {
		b.shutdown()
	}
	return err
}

func (b *Browser) shutdown() {
	if b.stop != nil {
		b.stop()
	}
	if b.proxy != nil {
		b.proxy.Close()
	}
	b.ctx, b.stop, b.proxy = nil, nil, nil
}

func dismissDialogs(tab context.Context) {
	for _, err := range chromedp.Events(tab, page.JavascriptDialogOpening) {
		if err != nil {
			return
		}
		_, _ = chromedp.Call(tab, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{})
	}
}

func describeBrowserError(address *url.URL, err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	slog.Warn("browser could not open a page", "host", address.Hostname(), "error", err)
	return fmt.Errorf("%s could not be opened in the browser", address.Hostname())
}
