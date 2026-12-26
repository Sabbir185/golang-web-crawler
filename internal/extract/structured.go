package extract

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Sabbir185/crawling/internal/shape"
)

const (
	maxFlattenDepth  = 3
	maxEmbeddedNodes = 50_000
	minEmbeddedMatch = 3
)

var (
	transparentParents = []string{"offers", "aggregaterating", "reviewrating", "pricespecification", "additionalproperty"}
	secondaryTypes     = []string{
		"Organization", "Corporation", "LocalBusiness", "Store", "OnlineStore", "WebSite", "WebPage", "ItemPage",
		"SearchAction", "Person", "ImageObject", "SiteNavigationElement", "ItemList", "CollectionPage",
	}
)

func linkedDataCandidates(root *goquery.Document) []candidate {
	var primary, secondary []candidate
	root.Find(`script[type="application/ld+json"]`).Each(func(_ int, script *goquery.Selection) {
		for _, node := range linkedNodes(decodeJSON(script.Text())) {
			kind := typeOf(node)
			found := typedCandidates(kind, node)
			if slices.Contains(secondaryTypes, kind) {
				secondary = append(secondary, found...)
			} else {
				primary = append(primary, found...)
			}
		}
	})
	return append(primary, secondary...)
}

func typedCandidates(kind string, node map[string]any) []candidate {
	if kind == "BreadcrumbList" {
		return []candidate{{names: []string{"breadcrumb"}, value: breadcrumbNames(node)}}
	}
	if slices.Contains(secondaryTypes, kind) {
		return flatten(node, kind, 1)
	}
	return flatten(node, "", 0)
}

func linkedNodes(value any) []map[string]any {
	switch v := value.(type) {
	case []any:
		var nodes []map[string]any
		for _, item := range v {
			nodes = append(nodes, linkedNodes(item)...)
		}
		return nodes
	case map[string]any:
		if graph, found := v["@graph"]; found {
			return linkedNodes(graph)
		}
		return []map[string]any{v}
	default:
		return nil
	}
}

func typeOf(node map[string]any) string {
	kind := toText(node["@type"])
	return kind[strings.LastIndex(kind, "/")+1:]
}

func breadcrumbNames(node map[string]any) any {
	elements, _ := node["itemListElement"].([]any)
	names := []any{}
	for _, element := range elements {
		object, _ := element.(map[string]any)
		name := toText(object["name"])
		if name == "" {
			name = toText(object["item"])
		}
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

func flatten(node map[string]any, parent string, depth int) []candidate {
	var found []candidate
	for _, key := range sortedKeys(node) {
		if strings.HasPrefix(key, "@") || node[key] == nil {
			continue
		}
		value := node[key]
		found = append(found, candidate{names: namesFor(parent, key), value: value})
		if canonical(key) == "reviews" {
			continue
		}

		child, nested := value.(map[string]any)
		if list, isList := value.([]any); isList && len(list) > 0 && slices.Contains(transparentParents, normalize(key)) {
			child, nested = list[0].(map[string]any)
		}
		if nested && depth < maxFlattenDepth {
			found = append(found, flatten(child, key, depth+1)...)
		}
	}
	return found
}

func namesFor(parent, key string) []string {
	if parent == "" {
		return []string{canonical(key)}
	}
	names := []string{canonical(parent + key)}
	if slices.Contains(transparentParents, normalize(parent)) {
		names = append(names, canonical(key))
	}
	return names
}

func microdataCandidates(root *goquery.Document) []candidate {
	var found []candidate
	root.Find("[itemscope]:not([itemprop])").Each(func(_ int, scope *goquery.Selection) {
		if scope.ParentsFiltered("[itemscope]").Length() == 0 {
			node := microdataNode(scope)
			found = append(found, typedCandidates(typeOf(node), node)...)
		}
	})
	loose := map[string]any{}
	root.Find("[itemprop]").Each(func(_ int, property *goquery.Selection) {
		if property.ParentsFiltered("[itemscope]").Length() == 0 {
			addProperty(loose, property)
		}
	})
	return append(found, flatten(loose, "", 0)...)
}

func microdataNode(scope *goquery.Selection) map[string]any {
	node := map[string]any{"@type": scope.AttrOr("itemtype", "")}
	scope.Find("[itemprop]").Each(func(_ int, property *goquery.Selection) {
		if property.ParentsFiltered("[itemscope]").First().IsSelection(scope) {
			addProperty(node, property)
		}
	})
	return node
}

func addProperty(node map[string]any, property *goquery.Selection) {
	var value any = propertyText(property)
	if _, scoped := property.Attr("itemscope"); scoped {
		value = microdataNode(property)
	}
	if value == "" {
		return
	}
	for _, name := range strings.Fields(property.AttrOr("itemprop", "")) {
		switch existing := node[name].(type) {
		case nil:
			node[name] = value
		case []any:
			node[name] = append(existing, value)
		default:
			node[name] = []any{existing, value}
		}
	}
}

func propertyText(property *goquery.Selection) string {
	for _, attr := range []string{"content", "datetime", "href", "src"} {
		if value := property.AttrOr(attr, ""); value != "" {
			return clean(value)
		}
	}
	return clean(nodeText(property))
}

func embeddedCandidates(root *goquery.Document, target shape.Shape) []candidate {
	wanted := map[string]bool{}
	for _, field := range target {
		wanted[canonical(field.Name)] = true
	}
	search := embeddedSearch{wanted: wanted, best: min(minEmbeddedMatch, len(wanted)) - 1}
	root.Find(`script#__NEXT_DATA__, script[type="application/json"]`).Each(func(_ int, script *goquery.Selection) {
		search.visit(decodeJSON(script.Text()))
	})
	return flatten(search.match, "", 0)
}

type embeddedSearch struct {
	wanted  map[string]bool
	visited int
	best    int
	match   map[string]any
}

func (s *embeddedSearch) visit(value any) {
	if s.visited++; s.visited > maxEmbeddedNodes {
		return
	}
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			s.visit(item)
		}
	case map[string]any:
		matched := map[string]bool{}
		for key, child := range v {
			if name := canonical(key); s.wanted[name] && child != nil {
				matched[name] = true
			}
		}
		if len(matched) > s.best {
			s.best, s.match = len(matched), v
		}
		for _, key := range sortedKeys(v) {
			s.visit(v[key])
		}
	}
}

func decodeJSON(text string) any {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil
	}
	return value
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
