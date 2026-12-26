package worker

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/Sabbir185/crawling/config"
	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/crawler"
	"github.com/Sabbir185/crawling/internal/job"
	"github.com/Sabbir185/crawling/internal/source"
)

const (
	pollInterval      = 2 * time.Second
	heartbeatInterval = 10 * time.Second
	cleanupInterval   = time.Hour
	releaseTimeout    = 5 * time.Second
	unexpectedFailure = "Something went wrong while processing this job"
)

type Worker struct {
	queue     *job.Queue
	pipeline  *pipeline
	parallel  int
	retention time.Duration
}

func New(queue *job.Queue, sources *source.Catalog, client *crawler.Client, cnf config.Crawl) *Worker {
	return &Worker{
		queue:     queue,
		pipeline:  &pipeline{queue: queue, sources: sources, client: client, concurrency: cnf.Concurrency},
		parallel:  cnf.MaxActiveJobs,
		retention: cnf.RetentionPeriod,
	}
}

func (w *Worker) Run(ctx context.Context) {
	var group sync.WaitGroup
	for range w.parallel {
		group.Go(func() { w.processJobs(ctx) })
	}
	group.Go(func() { w.cleanup(ctx) })
	group.Wait()
}

func (w *Worker) processJobs(ctx context.Context) {
	for ctx.Err() == nil {
		claimed, err := w.queue.Claim(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("claim job failed", "error", err)
		}
		if claimed != nil {
			w.process(ctx, claimed)
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(pollInterval):
		}
	}
}

func (w *Worker) process(ctx context.Context, claimed *entity.Job) {
	jobCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go w.keepAlive(jobCtx, cancel, claimed.ID)

	slog.Info("job started", "job_id", claimed.ID)
	result, err := w.runSafely(jobCtx, claimed)

	saveCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), releaseTimeout)
	defer stop()
	switch {
	case ctx.Err() != nil:
		err = w.queue.Release(saveCtx, claimed.ID)
	case jobCtx.Err() != nil:
		slog.Info("job cancelled", "job_id", claimed.ID)
		return
	case err != nil:
		slog.Error("job failed", "job_id", claimed.ID, "error", err)
		err = w.queue.Finish(saveCtx, claimed.ID, entity.JobFailed, unexpectedFailure)
	case result != nil:
		slog.Info("job finished", "job_id", claimed.ID, "status", result.status)
		err = w.queue.Finish(saveCtx, claimed.ID, result.status, result.message)
	}
	if err != nil {
		slog.Error("save job state failed", "job_id", claimed.ID, "error", err)
	}
}

func (w *Worker) runSafely(ctx context.Context, claimed *entity.Job) (result *outcome, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			slog.Error("job panicked", "job_id", claimed.ID, "error", cause, "stack", string(debug.Stack()))
			result, err = &outcome{status: entity.JobFailed, message: unexpectedFailure}, nil
		}
	}()
	return w.pipeline.run(ctx, claimed)
}

func (w *Worker) keepAlive(ctx context.Context, cancel context.CancelFunc, id string) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			active, err := w.queue.Heartbeat(ctx, id)
			if err == nil && !active {
				cancel()
				return
			}
		}
	}
}

func (w *Worker) cleanup(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		if err := w.queue.Cleanup(ctx, w.retention); err != nil && ctx.Err() == nil {
			slog.Error("cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
