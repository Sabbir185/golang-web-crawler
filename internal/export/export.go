package export

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/shape"
)

var unsafeName = regexp.MustCompile(`[^a-z0-9]+`)

type Format string

const (
	XLSX Format = "xlsx"
	JSON Format = "json"
)

type Report struct {
	Job    *entity.Job
	Shape  shape.Shape
	Items  []entity.Item
	Failed []entity.Item
}

type File struct {
	Name        string
	ContentType string
	write       func(io.Writer) error
	close       func() error
}

func (f *File) Send(w io.Writer) error {
	return f.write(w)
}

func (f *File) Close() error {
	return f.close()
}

func ParseFormat(value string) (Format, error) {
	switch format := Format(value); format {
	case "":
		return XLSX, nil
	case XLSX, JSON:
		return format, nil
	default:
		return "", errors.New("choose xlsx or json")
	}
}

func Build(report *Report, format Format) (*File, error) {
	if format == JSON {
		return buildJSON(report), nil
	}
	return buildWorkbook(report)
}

func fileName(report *Report, format Format) string {
	host := "data"
	if address, err := url.Parse(report.Job.ReferenceURL); err == nil {
		host = strings.Trim(unsafeName.ReplaceAllString(strings.ToLower(address.Hostname()), "-"), "-")
	}
	return fmt.Sprintf("%s-%s.%s", host, report.Job.CreatedAt.UTC().Format("20060102-1504"), format)
}

func formatTime(at *time.Time) string {
	if at == nil {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}
