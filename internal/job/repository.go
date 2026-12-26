package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Sabbir185/crawling/entity"
)

const (
	createLockKey = 7201
	jobColumns    = `id, reference_url, alternative_url, allow_alternative, shape, auto_shape, item_limit, status,
		source_name, source_url, alternative_used, blocked, block_reason, message, client_ip, created_at, finished_at`
)

type DailyLimits struct {
	PerClient int
	Total     int
}

type Usage int

const (
	WithinLimits Usage = iota
	ClientLimitReached
	TotalLimitReached
)

type Repository interface {
	Create(ctx context.Context, job *entity.Job, limits DailyLimits) (Usage, error)
	Find(ctx context.Context, id string) (*entity.Job, error)
	Cancel(ctx context.Context, id string) (bool, error)
	Counts(ctx context.Context, id string) (entity.ItemCounts, error)
	AbsentFields(ctx context.Context, id string) ([]string, error)
	DoneItems(ctx context.Context, id string, limit int) ([]entity.Item, error)
	FailedItems(ctx context.Context, id string) ([]entity.Item, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, job *entity.Job, limits DailyLimits) (Usage, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return WithinLimits, fmt.Errorf("begin create job: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, createLockKey); err != nil {
		return WithinLimits, fmt.Errorf("lock create job: %w", err)
	}
	var total, client int
	usage := `SELECT count(*), count(*) FILTER (WHERE client_ip = $1) FROM jobs WHERE created_at > now() - interval '1 day'`
	if err := tx.QueryRowContext(ctx, usage, job.ClientIP).Scan(&total, &client); err != nil {
		return WithinLimits, fmt.Errorf("count jobs: %w", err)
	}
	if client >= limits.PerClient {
		return ClientLimitReached, nil
	}
	if total >= limits.Total {
		return TotalLimitReached, nil
	}

	insert := `INSERT INTO jobs (id, reference_url, alternative_url, allow_alternative, shape, auto_shape, item_limit, client_ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err = tx.ExecContext(ctx, insert, job.ID, job.ReferenceURL, job.AlternativeURL, job.AllowAlternative,
		string(job.Shape), job.AutoShape, job.ItemLimit, job.ClientIP)
	if err != nil {
		return WithinLimits, fmt.Errorf("insert job: %w", err)
	}
	return WithinLimits, tx.Commit()
}

func (r *repository) Find(ctx context.Context, id string) (*entity.Job, error) {
	return scanJob(r.db.QueryRowContext(ctx, `SELECT `+jobColumns+` FROM jobs WHERE id = $1`, id))
}

func (r *repository) Cancel(ctx context.Context, id string) (bool, error) {
	query := `UPDATE jobs SET status = 'cancelled', finished_at = now()
		WHERE id = $1 AND status IN ('queued', 'probing', 'crawling')`
	return changed(r.db.ExecContext(ctx, query, id))
}

func (r *repository) Counts(ctx context.Context, id string) (entity.ItemCounts, error) {
	var counts entity.ItemCounts
	query := `SELECT count(*), count(*) FILTER (WHERE status = 'done'), count(*) FILTER (WHERE status = 'failed')
		FROM job_items WHERE job_id = $1`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&counts.Found, &counts.Done, &counts.Failed)
	if err != nil {
		return counts, fmt.Errorf("count items: %w", err)
	}
	return counts, nil
}

func (r *repository) AbsentFields(ctx context.Context, id string) ([]string, error) {
	query := `SELECT field FROM job_items, jsonb_array_elements_text(missing_fields) AS field
		WHERE job_id = $1 AND status = 'done'
		GROUP BY field
		HAVING count(*) = (SELECT count(*) FROM job_items WHERE job_id = $1 AND status = 'done')
		ORDER BY field`
	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("list absent fields: %w", err)
	}
	defer rows.Close()

	fields := []string{}
	for rows.Next() {
		var field string
		if err := rows.Scan(&field); err != nil {
			return nil, fmt.Errorf("scan absent field: %w", err)
		}
		fields = append(fields, field)
	}
	return fields, rows.Err()
}

func (r *repository) DoneItems(ctx context.Context, id string, limit int) ([]entity.Item, error) {
	return r.items(ctx, `status = 'done'`, id, limit)
}

func (r *repository) FailedItems(ctx context.Context, id string) ([]entity.Item, error) {
	return r.items(ctx, `status = 'failed'`, id, nil)
}

func (r *repository) items(ctx context.Context, condition, id string, limit any) ([]entity.Item, error) {
	query := `SELECT id, url, data, missing_fields, error, fetched_at FROM job_items
		WHERE job_id = $1 AND ` + condition + ` ORDER BY id LIMIT $2`
	rows, err := r.db.QueryContext(ctx, query, id, limit)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	var items []entity.Item
	for rows.Next() {
		var item entity.Item
		var data, missing []byte
		if err := rows.Scan(&item.ID, &item.URL, &data, &missing, &item.Error, &item.FetchedAt); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		if err := json.Unmarshal(missing, &item.MissingFields); err != nil {
			return nil, fmt.Errorf("item %d missing fields: %w", item.ID, err)
		}
		item.Data = data
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanJob(row *sql.Row) (*entity.Job, error) {
	var job entity.Job
	var shape []byte
	err := row.Scan(&job.ID, &job.ReferenceURL, &job.AlternativeURL, &job.AllowAlternative, &shape, &job.AutoShape, &job.ItemLimit,
		&job.Status, &job.SourceName, &job.SourceURL, &job.AlternativeUsed, &job.Blocked, &job.BlockReason,
		&job.Message, &job.ClientIP, &job.CreatedAt, &job.FinishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan job: %w", err)
	}
	job.Shape = shape
	return &job, nil
}

func changed(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}
