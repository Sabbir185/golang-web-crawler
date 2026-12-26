package source

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/Sabbir185/crawling/internal/crawler"
)

const maxPathWords = 3

var (
	wordPattern = regexp.MustCompile(`\p{L}{3,}`)
	searchKeys  = []string{"q", "query", "keyword", "keywords", "search", "s"}
	plainWords  = []string{
		"www", "shop", "store", "online", "index", "html", "htm", "php", "category", "categories", "collection",
		"collections", "product", "products", "item", "items", "list", "catalog", "catalogue", "search", "page", "all",
	}
)

func keywords(address *url.URL) string {
	words := []string{siteName(address)}
	for _, key := range searchKeys {
		if value := strings.TrimSpace(address.Query().Get(key)); value != "" {
			return strings.Join(append(words, value), " ")
		}
	}
	trail := strings.TrimSuffix(address.Path, path.Ext(address.Path))
	for _, word := range wordPattern.FindAllString(strings.ToLower(trail), -1) {
		if len(words) <= maxPathWords && !slices.Contains(plainWords, word) && !slices.Contains(words, word) {
			words = append(words, word)
		}
	}
	return strings.Join(words, " ")
}

func siteName(address *url.URL) string {
	name, _, _ := strings.Cut(crawler.SiteDomain(address), ".")
	return name
}
