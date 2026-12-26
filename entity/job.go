package entity

import (
	"encoding/json"
	"time"
)

type JobStatus string

const (
	JobQueued    JobStatus = "queued"
	JobProbing   JobStatus = "probing"
	JobCrawling  JobStatus = "crawling"
	JobCompleted JobStatus = "completed"
	JobPartial   JobStatus = "partial"
	JobFailed    JobStatus = "failed"
	JobCancelled JobStatus = "cancelled"
)

type Job struct {
	ID               string
	ReferenceURL     string
	AlternativeURL   string
	AllowAlternative bool
	Shape            json.RawMessage
	AutoShape        bool
	ItemLimit        int
	Status           JobStatus
	SourceName       string
	SourceURL        string
	AlternativeUsed  bool
	Blocked          bool
	BlockReason      string
	Message          string
	ClientIP         string
	CreatedAt        time.Time
	FinishedAt       *time.Time
}

func (j *Job) Exportable() bool {
	return j.Status == JobCompleted || j.Status == JobPartial || j.Status == JobCancelled
}

type ItemCounts struct {
	Found  int
	Done   int
	Failed int
}

type Item struct {
	ID            int64
	URL           string
	Data          json.RawMessage
	MissingFields []string
	Error         string
	FetchedAt     *time.Time
}
