package export

import (
	"encoding/json"
	"io"
)

type jsonFile struct {
	Meta  jsonMeta   `json:"meta"`
	Items []jsonItem `json:"items"`
}

type jsonMeta struct {
	RequestedURL    string `json:"requested_url"`
	SourceName      string `json:"source_name"`
	SourceURL       string `json:"source_url"`
	AlternativeUsed bool   `json:"alternative_used"`
	BlockReason     string `json:"block_reason,omitempty"`
	Requested       int    `json:"requested"`
	Count           int    `json:"count"`
	Failed          int    `json:"failed"`
}

type jsonItem struct {
	Source jsonSource      `json:"source"`
	Data   json.RawMessage `json:"data"`
}

type jsonSource struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	FetchedAt string `json:"fetched_at"`
}

func buildJSON(report *Report) *File {
	job := report.Job
	content := jsonFile{
		Meta: jsonMeta{
			RequestedURL:    job.ReferenceURL,
			SourceName:      job.SourceName,
			SourceURL:       job.SourceURL,
			AlternativeUsed: job.AlternativeUsed,
			BlockReason:     job.BlockReason,
			Requested:       job.ItemLimit,
			Count:           len(report.Items),
			Failed:          len(report.Failed),
		},
		Items: make([]jsonItem, len(report.Items)),
	}
	for i, item := range report.Items {
		content.Items[i] = jsonItem{
			Source: jsonSource{Name: job.SourceName, URL: item.URL, FetchedAt: formatTime(item.FetchedAt)},
			Data:   item.Data,
		}
	}

	return &File{
		Name:        fileName(report, JSON),
		ContentType: "application/json; charset=utf-8",
		close:       func() error { return nil },
		write: func(w io.Writer) error {
			encoder := json.NewEncoder(w)
			encoder.SetEscapeHTML(false)
			encoder.SetIndent("", "  ")
			return encoder.Encode(content)
		},
	}
}
