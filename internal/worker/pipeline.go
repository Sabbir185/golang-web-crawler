package worker

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/crawler"
	"github.com/Sabbir185/crawling/internal/job"
	"github.com/Sabbir185/crawling/internal/shape"
	"github.com/Sabbir185/crawling/internal/source"
)

type outcome struct {
	status  entity.JobStatus
	message string
}

func failure(format string, values ...any) *outcome {
	return &outcome{status: entity.JobFailed, message: fmt.Sprintf(format, values...)}
}

type pipeline struct {
	queue       *job.Queue
	sources     *source.Catalog
	client      *crawler.Client
	concurrency int
}

type task struct {
	job        *entity.Job
	source     *entity.Source
	target     shape.Shape
	browser    *crawler.Browser
	useBrowser bool
}

func (p *pipeline) run(ctx context.Context, claimed *entity.Job) (*outcome, error) {
	target, err := shape.Parse(claimed.Shape)
	if err != nil {
		return nil, err
	}
	current := &task{job: claimed, target: target, browser: p.client.NewBrowser()}
	defer current.browser.Close()

	if result, err := p.chooseSource(ctx, current); result != nil || err != nil {
		return result, err
	}
	if err := p.queue.StartCrawling(ctx, claimed.ID); err != nil {
		return nil, err
	}
	return p.crawl(ctx, current)
}

func sentence(err error) string {
	text := err.Error()
	first, _, _ := strings.Cut(text, " ")
	if text == "" || strings.Contains(first, ".") {
		return text
	}
	runes := []rune(text)
	return string(unicode.ToUpper(runes[0])) + string(runes[1:])
}
