package worker

import (
	"context"
	"fmt"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/extract"
)

const (
	batchSize      = 12
	minFailedBatch = 3
)

func (p *pipeline) crawl(ctx context.Context, current *task) (*outcome, error) {
	var stopped error
	for {
		counts, err := p.queue.Counts(ctx, current.job.ID)
		if err != nil {
			return nil, err
		}
		remaining := current.job.ItemLimit - counts.Done
		if remaining <= 0 || stopped != nil {
			return summarize(counts, current.job.ItemLimit, stopped), nil
		}
		items, err := p.queue.PendingItems(ctx, current.job.ID, min(remaining, batchSize))
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return summarize(counts, current.job.ItemLimit, nil), nil
		}
		if stopped, err = p.crawlBatch(ctx, current, items); err != nil {
			return nil, err
		}
		if isBlocked(stopped) && !current.job.AlternativeUsed {
			if err := p.recordProblem(ctx, current.job, stopped); err != nil {
				return nil, err
			}
		}
	}
}

func (p *pipeline) crawlBatch(ctx context.Context, current *task, items []entity.Item) (stopped, err error) {
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(p.concurrency)
	failures := make([]error, len(items))
	for i, item := range items {
		group.Go(func() error {
			document, fetchErr := p.readItem(groupCtx, current, item.URL)
			if groupCtx.Err() != nil {
				return groupCtx.Err()
			}
			if fetchErr != nil {
				failures[i] = fetchErr
				if err := p.queue.FailItem(groupCtx, item.ID, sentence(fetchErr)); err != nil {
					return err
				}
				if isBlocked(fetchErr) {
					return fetchErr
				}
				return nil
			}
			return p.saveItem(groupCtx, current, item, document)
		})
	}

	err = group.Wait()
	if isBlocked(err) {
		return err, nil
	}
	if err == nil && len(items) >= minFailedBatch && !slices.Contains(failures, nil) {
		return failures[len(failures)-1], nil
	}
	return nil, err
}

func (p *pipeline) saveItem(ctx context.Context, current *task, item entity.Item, document *extract.Document) error {
	record, missing := document.Extract(current.target)
	if !extract.Describes(current.target, record) {
		return p.queue.FailItem(ctx, item.ID, "This page does not describe an item")
	}
	data, err := current.target.Encode(record)
	if err != nil {
		return err
	}
	return p.queue.CompleteItem(ctx, item.ID, data, missing)
}

func summarize(counts entity.ItemCounts, limit int, stopped error) *outcome {
	reason := ""
	switch {
	case stopped != nil:
		reason = sentence(stopped)
	case counts.Failed > 0:
		reason = fmt.Sprintf("Pages that could not be read: %d", counts.Failed)
	}
	switch {
	case counts.Done >= limit:
		return &outcome{status: entity.JobCompleted}
	case counts.Done == 0:
		return failure("No items could be saved. %s", reason)
	case reason == "" && counts.Done == 1:
		return &outcome{status: entity.JobCompleted, message: "This address has one item."}
	case reason == "":
		return &outcome{status: entity.JobCompleted, message: fmt.Sprintf("This address has %d items in total.", counts.Done)}
	default:
		return &outcome{status: entity.JobPartial, message: fmt.Sprintf("%d of %d items were saved. %s", counts.Done, limit, reason)}
	}
}
