package source

import (
	"cmp"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/Sabbir185/crawling/entity"
)

const queryPlaceholder = "{query}"

type Catalog struct {
	sites []site
}

func NewCatalog() (*Catalog, error) {
	sites, err := readSites()
	if err != nil {
		return nil, err
	}
	return &Catalog{sites: sites}, nil
}

func (c *Catalog) Find(address *url.URL) *entity.Source {
	link := address.String()
	for _, known := range c.sites {
		if !slices.ContainsFunc(known.URLPrefixes, func(prefix string) bool { return strings.HasPrefix(link, prefix) }) {
			continue
		}
		found := &entity.Source{
			Name:           known.Name,
			ListURL:        link,
			PageParam:      known.PageParam,
			ItemURLPattern: known.ItemURLPattern,
			Fields:         maps.Clone(known.Fields),
		}
		for _, option := range known.Alternatives {
			if option.URL == link {
				found.Name = option.Name
				maps.Copy(found.Fields, option.Fields)
			}
		}
		return found
	}
	return &entity.Source{Name: address.Hostname(), ListURL: link}
}

func (c *Catalog) Alternatives(reference *url.URL) []string {
	host := strings.ToLower(reference.Hostname())
	target := reference.Path + "?" + reference.RawQuery
	var matches []alternative
	for _, known := range c.sites {
		for _, option := range known.Alternatives {
			if covers(option.Domain, host) && option.condition.MatchString(target) {
				matches = append(matches, option)
			}
		}
	}
	slices.SortStableFunc(matches, func(a, b alternative) int { return cmp.Compare(len(b.Domain), len(a.Domain)) })

	links := make([]string, len(matches))
	for i, match := range matches {
		links[i] = strings.ReplaceAll(match.URL, queryPlaceholder, url.PathEscape(keywords(reference)))
	}
	return links
}

func (c *Catalog) Domains() []string {
	domains := []string{}
	for _, known := range c.sites {
		for _, option := range known.Alternatives {
			if !slices.Contains(domains, option.Domain) {
				domains = append(domains, option.Domain)
			}
		}
	}
	return domains
}

func covers(domain, host string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain)
}
