package source

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"

	"github.com/Sabbir185/crawling/entity"
)

//go:embed sites/*.json
var siteFiles embed.FS

type site struct {
	Name           string                 `json:"name"`
	URLPrefixes    []string               `json:"url_prefixes"`
	ItemURLPattern string                 `json:"item_url_pattern"`
	PageParam      string                 `json:"page_param"`
	Fields         map[string]entity.Rule `json:"fields"`
	Alternatives   []alternative          `json:"alternatives"`
}

type alternative struct {
	Domain string                 `json:"for"`
	When   string                 `json:"when"`
	Name   string                 `json:"name"`
	URL    string                 `json:"url"`
	Fields map[string]entity.Rule `json:"fields"`

	condition *regexp.Regexp
}

func readSites() ([]site, error) {
	names, err := fs.Glob(siteFiles, "sites/*.json")
	if err != nil {
		return nil, err
	}
	sites := make([]site, len(names))
	for i, name := range names {
		if err := readSite(name, &sites[i]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return sites, nil
}

func readSite(name string, target *site) error {
	content, err := siteFiles.ReadFile(name)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if _, err := regexp.Compile(target.ItemURLPattern); err != nil {
		return err
	}
	if target.Fields == nil {
		target.Fields = map[string]entity.Rule{}
	}
	for i := range target.Alternatives {
		option := &target.Alternatives[i]
		if option.condition, err = regexp.Compile(option.When); err != nil {
			return err
		}
	}
	return nil
}
