package job

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Sabbir185/crawling/config"
	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/crawler"
	"github.com/Sabbir185/crawling/internal/export"
	"github.com/Sabbir185/crawling/internal/shape"
	"github.com/Sabbir185/crawling/pkg/httpx"
)

const (
	previewSize      = 50
	defaultItemLimit = 20
	maxURLLength     = 2000
)

type Service interface {
	Limits() *LimitsResponse
	Create(ctx context.Context, clientIP string, payload *CreateRequest) (*Response, error)
	Get(ctx context.Context, id string) (*Response, error)
	Records(ctx context.Context, id string) ([]RecordResponse, error)
	Report(ctx context.Context, id string) (*export.Report, error)
	Cancel(ctx context.Context, id string) (*Response, error)
}

type service struct {
	repo         Repository
	limits       config.Crawl
	savedDomains []string
}

func NewService(repo Repository, limits config.Crawl, savedDomains []string) Service {
	return &service{repo: repo, limits: limits, savedDomains: savedDomains}
}

func (s *service) Limits() *LimitsResponse {
	return &LimitsResponse{
		MaxItems:      s.limits.MaxItemsPerJob,
		DefaultItems:  s.defaultItems(),
		MaxJobsPerDay: s.limits.MaxJobsPerIP,
		RetentionDays: int(s.limits.RetentionPeriod / (24 * time.Hour)),
		SavedDomains:  s.savedDomains,
	}
}

func (s *service) defaultItems() int {
	return min(defaultItemLimit, s.limits.MaxItemsPerJob)
}

func (s *service) Create(ctx context.Context, clientIP string, payload *CreateRequest) (*Response, error) {
	created := &entity.Job{
		ID:               uuid.NewString(),
		ReferenceURL:     strings.TrimSpace(payload.ReferenceURL),
		AlternativeURL:   strings.TrimSpace(payload.AlternativeURL),
		AllowAlternative: payload.AllowAlternative,
		Shape:            payload.Shape,
		ItemLimit:        s.defaultItems(),
		ClientIP:         clientIP,
	}
	if payload.ItemLimit != nil {
		created.ItemLimit = *payload.ItemLimit
	}
	if len(created.Shape) == 0 || string(created.Shape) == "null" {
		created.Shape, created.AutoShape = shape.Default(), true
	}
	if err := s.validate(created); err != nil {
		return nil, err
	}
	usage, err := s.repo.Create(ctx, created, DailyLimits{PerClient: s.limits.MaxJobsPerIP, Total: s.limits.MaxJobsPerDay})
	if err != nil {
		return nil, err
	}
	switch usage {
	case ClientLimitReached:
		return nil, tooManyJobs(fmt.Sprintf("You can start %d jobs per day. Please try again tomorrow", s.limits.MaxJobsPerIP))
	case TotalLimitReached:
		return nil, tooManyJobs("The service has reached its daily limit. Please try again tomorrow")
	}
	return s.Get(ctx, created.ID)
}

func (s *service) Get(ctx context.Context, id string) (*Response, error) {
	found, err := s.find(ctx, id)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.Counts(ctx, id)
	if err != nil {
		return nil, err
	}
	absent := []string{}
	if !found.AutoShape {
		if absent, err = s.repo.AbsentFields(ctx, id); err != nil {
			return nil, err
		}
	}
	return toResponse(found, counts, absent), nil
}

func (s *service) Records(ctx context.Context, id string) ([]RecordResponse, error) {
	if _, err := s.find(ctx, id); err != nil {
		return nil, err
	}
	items, err := s.repo.DoneItems(ctx, id, previewSize)
	if err != nil {
		return nil, err
	}
	records := make([]RecordResponse, len(items))
	for i, item := range items {
		records[i] = RecordResponse{URL: item.URL, FetchedAt: item.FetchedAt, Data: item.Data}
	}
	return records, nil
}

func (s *service) Report(ctx context.Context, id string) (*export.Report, error) {
	found, err := s.find(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found.Exportable() {
		return nil, httpx.NewAppError(http.StatusConflict, httpx.CodeConflict, "The file is not ready yet", nil)
	}
	target, err := shape.Parse(found.Shape)
	if err != nil {
		return nil, fmt.Errorf("job %s shape: %w", id, err)
	}
	items, err := s.repo.DoneItems(ctx, id, found.ItemLimit)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, httpx.NewAppError(http.StatusConflict, httpx.CodeConflict, "This job has no data to download", nil)
	}
	failed, err := s.repo.FailedItems(ctx, id)
	if err != nil {
		return nil, err
	}
	return &export.Report{Job: found, Shape: target, Items: items, Failed: failed}, nil
}

func (s *service) Cancel(ctx context.Context, id string) (*Response, error) {
	if _, err := s.find(ctx, id); err != nil {
		return nil, err
	}
	cancelled, err := s.repo.Cancel(ctx, id)
	if err != nil {
		return nil, err
	}
	if !cancelled {
		return nil, httpx.NewAppError(http.StatusConflict, httpx.CodeConflict, "This job has already finished", nil)
	}
	return s.Get(ctx, id)
}

func (s *service) find(ctx context.Context, id string) (*entity.Job, error) {
	if uuid.Validate(id) != nil {
		return nil, jobNotFound()
	}
	found, err := s.repo.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if found == nil {
		return nil, jobNotFound()
	}
	return found, nil
}

func (s *service) validate(job *entity.Job) error {
	problems := map[string]string{}
	if err := checkURL(job.ReferenceURL); err != "" {
		problems["reference_url"] = err
	}
	if job.AlternativeURL != "" {
		if err := checkURL(job.AlternativeURL); err != "" {
			problems["alternative_url"] = err
		} else if job.AlternativeURL == job.ReferenceURL {
			problems["alternative_url"] = "Use a different address from the main one"
		}
	}
	if _, err := shape.Parse(job.Shape); err != nil {
		problems["shape"] = err.Error()
	}
	if job.ItemLimit < 1 {
		problems["item_limit"] = "must be at least 1"
	}
	if len(problems) > 0 {
		return httpx.NewAppError(http.StatusUnprocessableEntity, httpx.CodeValidationError, "Please check the highlighted fields", problems)
	}
	if job.ItemLimit > s.limits.MaxItemsPerJob {
		message := fmt.Sprintf("Maximum %d items per job", s.limits.MaxItemsPerJob)
		return httpx.NewAppError(http.StatusUnprocessableEntity, httpx.CodeLimitExceeded, message, map[string]int{"max_items": s.limits.MaxItemsPerJob})
	}
	return nil
}

func checkURL(raw string) string {
	if len(raw) > maxURLLength {
		return "the address is too long"
	}
	if _, err := crawler.ParseURL(raw); err != nil {
		return err.Error()
	}
	return ""
}

func jobNotFound() error {
	return httpx.NewAppError(http.StatusNotFound, httpx.CodeNotFound, "This job was not found or has expired", nil)
}

func tooManyJobs(message string) error {
	return httpx.NewAppError(http.StatusTooManyRequests, httpx.CodeRateLimited, message, nil)
}
