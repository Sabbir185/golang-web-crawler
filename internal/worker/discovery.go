package worker

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"

	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/crawler"
	"github.com/Sabbir185/crawling/internal/extract"
)

const (
	maxListPages = 60
	minSpare     = 2
)

var errNoItems = errors.New("no items were found at this address. Use a page that lists items, or the page of one item")

type linkCollector struct {
	pattern *regexp.Regexp
	wanted  int
	found   []string
}

func (c *linkCollector) add(page *crawler.Page) (next *url.URL, grew bool, err error) {
	links, err := crawler.FindLinks(page, c.pattern)
	if err != nil {
		return nil, false, err
	}
	before := len(c.found)
	for _, item := range links.Items {
		if link := item.String(); !slices.Contains(c.found, link) {
			c.found = append(c.found, link)
		}
	}
	if c.pattern == nil && len(links.Items) > 0 {
		c.pattern = crawler.ItemPattern(links.Items[0])
	}
	return links.Next, len(c.found) > before, nil
}

func (c *linkCollector) full() bool {
	return len(c.found) >= c.wanted
}

func (c *linkCollector) links() []string {
	return c.found[:min(len(c.found), c.wanted)]
}

func (p *pipeline) findItems(ctx context.Context, current *task, from *entity.Source, address *url.URL) ([]string, error) {
	limit := current.job.ItemLimit
	collector := &linkCollector{wanted: limit + max(minSpare, limit/10)}
	if from.ItemURLPattern != "" {
		pattern, err := regexp.Compile(from.ItemURLPattern)
		if err != nil {
			return nil, err
		}
		if pattern.MatchString(address.String()) {
			return []string{address.String()}, nil
		}
		collector.pattern = pattern
	}

	single, err := p.readLists(ctx, current, from, address, collector)
	if err != nil {
		return nil, err
	}
	if !single && len(collector.found) == 0 && current.browser != nil {
		if single, err = p.browseLists(ctx, current, from, address, collector); err != nil {
			return nil, err
		}
	}
	switch {
	case single:
		return []string{address.String()}, nil
	case len(collector.found) == 0:
		return nil, errNoItems
	default:
		return collector.links(), nil
	}
}

func (p *pipeline) readLists(ctx context.Context, current *task, from *entity.Source, address *url.URL, collector *linkCollector) (bool, error) {
	for number := 1; number <= maxListPages && !collector.full(); number++ {
		page, err := p.client.Fetch(ctx, address)
		if err != nil {
			if len(collector.found) > 0 {
				return false, nil
			}
			return false, err
		}
		if number == 1 && isProduct(current, from, page) {
			return true, nil
		}
		next, grew, err := collector.add(page)
		if err != nil {
			return false, err
		}
		if number == 1 && !grew && describesItem(current, from, page) {
			return true, nil
		}
		if !grew {
			return false, nil
		}
		if address = nextPage(from, address, next, number); address == nil {
			return false, nil
		}
	}
	return false, nil
}

func (p *pipeline) browseLists(ctx context.Context, current *task, from *entity.Source, address *url.URL, collector *linkCollector) (bool, error) {
	single := false
	first := true
	err := current.browser.Browse(ctx, address, func(page *crawler.Page) (bool, error) {
		if first && isProduct(current, from, page) {
			single = true
			return false, nil
		}
		_, grew, err := collector.add(page)
		if err != nil {
			return false, err
		}
		single = first && !grew && describesItem(current, from, page)
		first = false
		return grew && !collector.full(), nil
	})
	if err != nil && len(collector.found) > 0 {
		return false, nil
	}
	return single, err
}

func isProduct(current *task, from *entity.Source, page *crawler.Page) bool {
	if from.ItemURLPattern != "" {
		return false
	}
	document, err := extract.Read(page.URL, page.Body, from.Fields, current.target)
	return err == nil && document.IsProduct()
}

func describesItem(current *task, from *entity.Source, page *crawler.Page) bool {
	if from.ItemURLPattern != "" {
		return false
	}
	document, err := extract.Read(page.URL, page.Body, from.Fields, current.target)
	if err != nil {
		return false
	}
	record, _ := document.Extract(current.target)
	return extract.Describes(current.target, record)
}

func nextPage(from *entity.Source, address, next *url.URL, number int) *url.URL {
	if from.PageParam == "" {
		return next
	}
	following := *address
	query := following.Query()
	query.Set(from.PageParam, fmt.Sprint(number+1))
	following.RawQuery = query.Encode()
	return &following
}
