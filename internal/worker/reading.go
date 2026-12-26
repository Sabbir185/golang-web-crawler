package worker

import (
	"context"

	"github.com/Sabbir185/crawling/internal/crawler"
	"github.com/Sabbir185/crawling/internal/extract"
)

func (p *pipeline) chooseReader(ctx context.Context, current *task, link string) error {
	current.useBrowser = false
	plain, err := p.readItem(ctx, current, link)
	if err != nil {
		return err
	}
	if current.browser == nil || len(current.source.Fields) > 0 {
		return nil
	}
	current.useBrowser = true
	rendered, err := p.readItem(ctx, current, link)
	if err != nil {
		current.useBrowser = false
		return nil
	}
	_, missingPlain := plain.Extract(current.target)
	_, missingRendered := rendered.Extract(current.target)
	current.useBrowser = len(missingRendered) < len(missingPlain)
	return nil
}

func (p *pipeline) readItem(ctx context.Context, current *task, link string) (*extract.Document, error) {
	address, err := crawler.ParseURL(link)
	if err != nil {
		return nil, err
	}
	fetch := p.client.Fetch
	if current.useBrowser {
		fetch = current.browser.Fetch
	}
	page, err := fetch(ctx, address)
	if err != nil {
		return nil, err
	}
	return extract.Read(page.URL, page.Body, current.source.Fields, current.target)
}
