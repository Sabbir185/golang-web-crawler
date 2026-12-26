package worker

import (
	"context"
	"errors"
	"log/slog"
	"net/url"

	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/crawler"
)

func (p *pipeline) chooseSource(ctx context.Context, current *task) (*outcome, error) {
	if current.job.SourceURL != "" {
		return nil, p.resumeSource(ctx, current)
	}
	reference, err := crawler.ParseURL(current.job.ReferenceURL)
	if err != nil {
		return failure("%s", sentence(err)), nil
	}

	current.job.Blocked, current.job.BlockReason = false, ""
	problem, err := p.open(ctx, current, reference.String())
	if err != nil || problem == nil {
		return nil, err
	}
	if err := p.recordProblem(ctx, current.job, problem); err != nil {
		return nil, err
	}
	return p.chooseAlternative(ctx, current, reference)
}

func (p *pipeline) chooseAlternative(ctx context.Context, current *task, reference *url.URL) (*outcome, error) {
	current.job.AlternativeUsed = true
	var rejected error
	for _, link := range p.alternatives(current.job, reference) {
		var err error
		if rejected, err = p.open(ctx, current, link); err != nil || rejected == nil {
			return nil, err
		}
		slog.Info("alternative source rejected", "job_id", current.job.ID, "source", link, "reason", rejected)
	}
	switch {
	case rejected != nil:
		return failure("%s. The other source could not be used either: %s", current.job.BlockReason, rejected), nil
	case current.job.AllowAlternative:
		return failure("%s. No other source is saved for this site", current.job.BlockReason), nil
	default:
		return failure("%s", current.job.BlockReason), nil
	}
}

func (p *pipeline) alternatives(claimed *entity.Job, reference *url.URL) []string {
	var links []string
	if claimed.AlternativeURL != "" {
		links = append(links, claimed.AlternativeURL)
	}
	if claimed.AllowAlternative {
		links = append(links, p.sources.Alternatives(reference)...)
	}
	return links
}

func (p *pipeline) open(ctx context.Context, current *task, link string) (problem, err error) {
	address, err := crawler.ParseURL(link)
	if err != nil {
		return err, nil
	}
	candidate := p.sources.Find(address)

	links, problem := p.findItems(ctx, current, candidate, address)
	if problem == nil {
		current.source = candidate
		if readErr := p.chooseReader(ctx, current, links[0]); isBlocked(readErr) {
			problem = readErr
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if problem != nil {
		return problem, nil
	}
	if err := p.queue.AddItems(ctx, current.job.ID, links); err != nil {
		return nil, err
	}
	return nil, p.saveSource(ctx, current)
}

func (p *pipeline) saveSource(ctx context.Context, current *task) error {
	current.job.SourceName, current.job.SourceURL = current.source.Name, current.source.ListURL
	return p.queue.SaveSource(ctx, current.job)
}

func (p *pipeline) recordProblem(ctx context.Context, claimed *entity.Job, problem error) error {
	claimed.Blocked, claimed.BlockReason = isBlocked(problem), sentence(problem)
	return p.queue.SaveSource(ctx, claimed)
}

func (p *pipeline) resumeSource(ctx context.Context, current *task) error {
	address, err := crawler.ParseURL(current.job.SourceURL)
	if err != nil {
		return err
	}
	current.source = p.sources.Find(address)
	items, err := p.queue.PendingItems(ctx, current.job.ID, 1)
	if err != nil || len(items) == 0 {
		return err
	}
	if err := p.chooseReader(ctx, current, items[0].URL); err != nil {
		slog.Info("first page could not be read again", "job_id", current.job.ID, "reason", err)
	}
	return ctx.Err()
}

func isBlocked(err error) bool {
	var blocked *crawler.BlockedError
	return errors.As(err, &blocked)
}
