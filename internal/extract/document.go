package extract

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Sabbir185/crawling/entity"
	"github.com/Sabbir185/crawling/internal/shape"
)

var generalNames = []string{"name", "description", "image", "url", "breadcrumb", "category", "keywords"}

type candidate struct {
	names []string
	value any
}

type Document struct {
	root       *goquery.Document
	base       *url.URL
	candidates []candidate
}

func Read(address *url.URL, body string, profile map[string]entity.Rule, target shape.Shape) (*Document, error) {
	root, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("read page: %w", err)
	}
	doc := &Document{root: root, base: address}
	doc.add(profileCandidates(root, profile)...)
	doc.add(candidate{names: []string{"url"}, value: address.String()})
	doc.add(linkedDataCandidates(root)...)
	doc.add(microdataCandidates(root)...)
	doc.add(embeddedCandidates(root, target)...)
	doc.add(tableCandidates(readTables(root))...)
	doc.add(labelCandidates(root)...)
	doc.add(headingCandidates(root)...)
	doc.add(metaCandidates(root)...)
	doc.add(offerCandidates(root)...)
	doc.add(classCandidates(root)...)
	doc.add(fallbackCandidates(root)...)
	return doc, nil
}

func (d *Document) IsProduct() bool {
	if d.root.Find(`meta[property="og:type"]`).First().AttrOr("content", "") == "product" {
		return true
	}
	products := 0
	d.root.Find(`script[type="application/ld+json"]`).Each(func(_ int, script *goquery.Selection) {
		for _, node := range linkedNodes(decodeJSON(script.Text())) {
			if kind := typeOf(node); kind == "Product" || kind == "ProductGroup" {
				products++
			}
		}
	})
	return products == 1
}

func Describes(target shape.Shape, record shape.Record) bool {
	specific := func(name string) bool { return !slices.Contains(generalNames, canonical(name)) }
	wanted := slices.ContainsFunc(target, func(field shape.Field) bool { return specific(field.Name) })
	for name := range record {
		if name = canonical(name); specific(name) || !wanted && name != "url" {
			return true
		}
	}
	return false
}

func (d *Document) add(found ...candidate) {
	d.candidates = append(d.candidates, found...)
}

func (d *Document) byName(name string) []any {
	var values []any
	for _, found := range d.candidates {
		if slices.Contains(found.names, name) {
			values = append(values, found.value)
		}
	}
	return values
}

func profileCandidates(root *goquery.Document, profile map[string]entity.Rule) []candidate {
	var found []candidate
	for _, name := range sortedKeys(profile) {
		if value := evaluate(root.Selection, profile[name]); value != nil {
			found = append(found, candidate{names: []string{canonical(name)}, value: value})
		}
	}
	return found
}
