package crawler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html/charset"

	"github.com/Sabbir185/crawling/config"
)

const (
	busyAttempts   = 3
	silentAttempts = 2
	maxRedirects   = 5
	firstBackoff   = 5 * time.Second
	maxRetryPause  = 60 * time.Second
	connectTimeout = 10 * time.Second
	acceptHeader   = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.5"
	languageHeader = "ja,en;q=0.8,*;q=0.5"
)

var browserNames = []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "headless-shell"}

type Page struct {
	URL  *url.URL
	Body string
}

type BlockedError struct {
	Host   string
	Reason string
}

func (e *BlockedError) Error() string {
	return fmt.Sprintf("%s does not allow automated access (%s)", e.Host, e.Reason)
}

type temporaryError struct {
	message  string
	pause    time.Duration
	attempts int
}

func (e *temporaryError) Error() string {
	return e.message
}

var errPageTooLarge = errors.New("the page is larger than the allowed size")

type redirectError struct {
	error
}

func (e *redirectError) Unwrap() error {
	return e.error
}

type Client struct {
	http           *http.Client
	pace           *pacer
	robots         *robotsCache
	botName        string
	maxPageSize    int64
	browserPath    string
	browserSandbox bool
}

func NewClient(cnf config.Crawl) *Client {
	client := &Client{
		pace:           newPacer(cnf.Delay),
		robots:         newRobotsCache(),
		botName:        cnf.BotName,
		maxPageSize:    cnf.MaxPageSize,
		browserPath:    findBrowser(cnf.BrowserPath),
		browserSandbox: cnf.BrowserSandbox,
	}
	client.http = &http.Client{
		Timeout: cnf.RequestTimeout,
		Transport: &http.Transport{
			DialContext:         newGuardedDialer().DialContext,
			TLSHandshakeTimeout: connectTimeout,
			IdleConnTimeout:     90 * time.Second,
			MaxIdleConnsPerHost: cnf.Concurrency,
			ForceAttemptHTTP2:   true,
		},
		CheckRedirect: client.checkRedirect,
	}
	return client
}

func newGuardedDialer() *net.Dialer {
	return &net.Dialer{Timeout: connectTimeout, Control: rejectPrivateAddress}
}

func findBrowser(configured string) string {
	names := browserNames
	if configured != "" {
		names = []string{configured}
	}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	slog.Warn("no Chrome browser was found, pages that need JavaScript cannot be read")
	return ""
}

func (c *Client) userAgent() string {
	return fmt.Sprintf("Mozilla/5.0 (compatible; %s/1.0)", c.botName)
}

func (c *Client) Fetch(ctx context.Context, address *url.URL) (*Page, error) {
	if err := c.checkRobots(ctx, address); err != nil {
		return nil, err
	}

	return retry(ctx, c.pace, address.Host, func() (*Page, error) {
		return c.fetchOnce(ctx, address)
	})
}

func retry[T any](ctx context.Context, pace *pacer, host string, request func() (T, error)) (T, error) {
	backoff := firstBackoff
	for attempt := 1; ; attempt++ {
		result, err := request()
		if err == nil || ctx.Err() != nil {
			return result, err
		}
		var temporary *temporaryError
		if !errors.As(err, &temporary) || attempt >= temporary.attempts {
			return result, err
		}
		pace.hold(host, max(backoff, temporary.pause))
		backoff *= 2
	}
}

func (c *Client) fetchOnce(ctx context.Context, address *url.URL) (*Page, error) {
	resp, err := c.get(ctx, address)
	if err != nil {
		return nil, describeNetworkError(address, err)
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}
	if kind := resp.Header.Get("Content-Type"); kind != "" && !strings.Contains(kind, "html") && !strings.Contains(kind, "text/plain") {
		return nil, fmt.Errorf("%s returned %s instead of a web page", address.Hostname(), kind)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, c.maxPageSize+1))
	if err != nil {
		return nil, describeNetworkError(address, err)
	}
	if int64(len(raw)) > c.maxPageSize {
		return nil, errPageTooLarge
	}
	body, err := decode(raw, resp.Header.Get("Content-Type"))
	if err != nil {
		return nil, err
	}
	if reason := challengeReason(body); reason != "" {
		return nil, &BlockedError{Host: resp.Request.URL.Hostname(), Reason: reason}
	}
	return &Page{URL: resp.Request.URL, Body: body}, nil
}

func (c *Client) get(ctx context.Context, address *url.URL) (*http.Response, error) {
	if err := c.pace.wait(ctx, address.Host); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent())
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("Accept-Language", languageHeader)
	return c.http.Do(req)
}

func (c *Client) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return &redirectError{errors.New("the site redirects too many times")}
	}
	if _, err := ParseURL(req.URL.String()); err != nil {
		return &redirectError{err}
	}
	if req.URL.Path == robotsPath {
		return nil
	}
	if err := c.checkRobots(req.Context(), req.URL); err != nil {
		return &redirectError{err}
	}
	return nil
}

func checkResponse(resp *http.Response) error {
	return checkStatus(resp.StatusCode, resp.Request.URL.Hostname(), resp.Header)
}

func checkStatus(code int, host string, header http.Header) error {
	switch {
	case code == http.StatusOK:
		return nil
	case code == http.StatusUnauthorized, code == http.StatusForbidden, code == http.StatusUnavailableForLegalReasons:
		return &BlockedError{Host: host, Reason: "HTTP " + strconv.Itoa(code)}
	case code == http.StatusTooManyRequests, code >= http.StatusInternalServerError:
		return &temporaryError{
			message:  fmt.Sprintf("%s is busy (HTTP %d)", host, code),
			pause:    retryAfter(header),
			attempts: busyAttempts,
		}
	default:
		return fmt.Errorf("%s answered with HTTP %d", host, code)
	}
}

func retryAfter(header http.Header) time.Duration {
	value := header.Get("Retry-After")
	if seconds, err := strconv.Atoi(value); err == nil {
		return min(max(time.Duration(seconds)*time.Second, 0), maxRetryPause)
	}
	if at, err := http.ParseTime(value); err == nil {
		return min(max(time.Until(at), 0), maxRetryPause)
	}
	return 0
}

func describeNetworkError(address *url.URL, err error) error {
	var redirect *redirectError
	if errors.As(err, &redirect) {
		return redirect.Unwrap()
	}
	if errors.Is(err, errPrivateAddress) {
		return errPrivateAddress
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	var dns *net.DNSError
	if errors.As(err, &dns) && dns.IsNotFound {
		return fmt.Errorf("%s could not be found", address.Hostname())
	}
	return &temporaryError{message: address.Hostname() + " did not answer in time", attempts: silentAttempts}
}

func decode(raw []byte, contentType string) (string, error) {
	encoding, _, _ := charset.DetermineEncoding(raw, contentType)
	decoded, err := encoding.NewDecoder().Bytes(raw)
	if err != nil {
		return "", errors.New("the page text could not be decoded")
	}
	return string(decoded), nil
}
