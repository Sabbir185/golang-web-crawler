package job

import (
	"encoding/json"
	"time"

	"github.com/Sabbir185/crawling/entity"
)

type LimitsResponse struct {
	MaxItems      int      `json:"max_items"`
	DefaultItems  int      `json:"default_items"`
	MaxJobsPerDay int      `json:"max_jobs_per_day"`
	RetentionDays int      `json:"retention_days"`
	SavedDomains  []string `json:"saved_domains"`
}

type CreateRequest struct {
	ReferenceURL     string          `json:"reference_url"`
	AlternativeURL   string          `json:"alternative_url"`
	AllowAlternative bool            `json:"allow_alternative"`
	Shape            json.RawMessage `json:"shape"`
	ItemLimit        *int            `json:"item_limit"`
}

type SourceResponse struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Alternative bool   `json:"alternative"`
}

type CountsResponse struct {
	Found  int `json:"found"`
	Done   int `json:"done"`
	Failed int `json:"failed"`
}

type Response struct {
	ID               string           `json:"id"`
	ReferenceURL     string           `json:"reference_url"`
	AlternativeURL   string           `json:"alternative_url"`
	AllowAlternative bool             `json:"allow_alternative"`
	Shape            json.RawMessage  `json:"shape"`
	AutoShape        bool             `json:"auto_shape"`
	ItemLimit        int              `json:"item_limit"`
	Status           entity.JobStatus `json:"status"`
	Source           *SourceResponse  `json:"source"`
	Blocked          bool             `json:"blocked"`
	BlockReason      string           `json:"block_reason"`
	Message          string           `json:"message"`
	Counts           CountsResponse   `json:"counts"`
	AbsentFields     []string         `json:"absent_fields"`
	CreatedAt        time.Time        `json:"created_at"`
	FinishedAt       *time.Time       `json:"finished_at"`
}

type RecordResponse struct {
	URL       string          `json:"url"`
	FetchedAt *time.Time      `json:"fetched_at"`
	Data      json.RawMessage `json:"data"`
}

func toResponse(job *entity.Job, counts entity.ItemCounts, absent []string) *Response {
	response := &Response{
		ID:               job.ID,
		ReferenceURL:     job.ReferenceURL,
		AlternativeURL:   job.AlternativeURL,
		AllowAlternative: job.AllowAlternative,
		Shape:            job.Shape,
		AutoShape:        job.AutoShape,
		ItemLimit:        job.ItemLimit,
		Status:           job.Status,
		Blocked:          job.Blocked,
		BlockReason:      job.BlockReason,
		Message:          job.Message,
		Counts:           CountsResponse(counts),
		AbsentFields:     absent,
		CreatedAt:        job.CreatedAt,
		FinishedAt:       job.FinishedAt,
	}
	if job.SourceURL != "" {
		response.Source = &SourceResponse{Name: job.SourceName, URL: job.SourceURL, Alternative: job.AlternativeUsed}
	}
	return response
}
