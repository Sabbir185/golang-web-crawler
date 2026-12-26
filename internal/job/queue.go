package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Sabbir185/crawling/entity"
)

const (
	maxClaims   = 5
	activeState = `status IN ('probing', 'crawling')`
	staleState  = activeState + ` AND heartbeat_at < now() - interval '1 minute'`
)

type Queue struct {
	repository
}

func NewQueue(db *sql.DB) *Queue {
	return &Queue{repository{db: db}}
}

func (q *Queue) Claim(ctx context.Context) (*entity.Job, error) {
	query := `UPDATE jobs SET status = 'probing', attempts = attempts + 1, heartbeat_at = now()
		WHERE id = (
			SELECT id FROM jobs
			WHERE attempts < $1 AND (status = 'queued' OR ` + staleState + `)
			ORDER BY created_at
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING ` + jobColumns
	return scanJob(q.db.QueryRowContext(ctx, query, maxClaims))
}

func (q *Queue) Heartbeat(ctx context.Context, id string) (bool, error) {
	return changed(q.db.ExecContext(ctx, `UPDATE jobs SET heartbeat_at = now() WHERE id = $1 AND `+activeState, id))
}

func (q *Queue) Release(ctx context.Context, id string) error {
	query := `UPDATE jobs SET status = 'queued', attempts = attempts - 1 WHERE id = $1 AND ` + activeState
	_, err := q.db.ExecContext(ctx, query, id)
	return err
}

func (q *Queue) SaveSource(ctx context.Context, job *entity.Job) error {
	query := `UPDATE jobs SET source_name = $2, source_url = $3, alternative_used = $4,
		blocked = $5, block_reason = $6 WHERE id = $1`
	_, err := q.db.ExecContext(ctx, query, job.ID, job.SourceName, job.SourceURL, job.AlternativeUsed,
		job.Blocked, job.BlockReason)
	return err
}

func (q *Queue) AddItems(ctx context.Context, id string, urls []string) error {
	query := `INSERT INTO job_items (job_id, url)
		SELECT $1, url FROM unnest($2::text[]) WITH ORDINALITY AS list (url, position) ORDER BY position
		ON CONFLICT (job_id, url) DO NOTHING`
	_, err := q.db.ExecContext(ctx, query, id, urls)
	return err
}

func (q *Queue) StartCrawling(ctx context.Context, id string) error {
	query := `UPDATE jobs SET status = 'crawling' WHERE id = $1 AND ` + activeState
	_, err := q.db.ExecContext(ctx, query, id)
	return err
}

func (q *Queue) PendingItems(ctx context.Context, id string, limit int) ([]entity.Item, error) {
	return q.items(ctx, `status = 'pending'`, id, limit)
}

func (q *Queue) CompleteItem(ctx context.Context, itemID int64, data json.RawMessage, missing []string) error {
	names, err := json.Marshal(missing)
	if err != nil {
		return err
	}
	query := `UPDATE job_items SET status = 'done', data = $2, missing_fields = $3, fetched_at = now() WHERE id = $1`
	_, err = q.db.ExecContext(ctx, query, itemID, string(data), string(names))
	return err
}

func (q *Queue) FailItem(ctx context.Context, itemID int64, reason string) error {
	_, err := q.db.ExecContext(ctx, `UPDATE job_items SET status = 'failed', error = $2 WHERE id = $1`, itemID, reason)
	return err
}

func (q *Queue) Finish(ctx context.Context, id string, status entity.JobStatus, message string) error {
	query := `UPDATE jobs SET status = $2, message = $3, finished_at = now() WHERE id = $1 AND ` + activeState
	_, err := q.db.ExecContext(ctx, query, id, status, message)
	return err
}

func (q *Queue) Cleanup(ctx context.Context, retention time.Duration) error {
	expired := `DELETE FROM jobs WHERE created_at < now() - make_interval(secs => $1)`
	if _, err := q.db.ExecContext(ctx, expired, retention.Seconds()); err != nil {
		return fmt.Errorf("delete expired jobs: %w", err)
	}
	abandoned := `UPDATE jobs SET status = 'failed', message = 'The job stopped unexpectedly', finished_at = now()
		WHERE attempts >= $1 AND ` + staleState
	if _, err := q.db.ExecContext(ctx, abandoned, maxClaims); err != nil {
		return fmt.Errorf("fail abandoned jobs: %w", err)
	}
	return nil
}
