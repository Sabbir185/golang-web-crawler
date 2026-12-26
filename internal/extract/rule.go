package extract

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/andybalholm/cascadia"

	"github.com/Sabbir185/crawling/entity"
)

func evaluate(scope *goquery.Selection, rule entity.Rule) any {
	matcher, err := cascadia.Compile(rule.Selector)
	if err != nil {
		return nil
	}
	nodes := scope.FindMatcher(matcher)

	if len(rule.Fields) > 0 {
		return evaluateObjects(nodes, rule.Fields)
	}
	var values []any
	nodes.Each(func(_ int, node *goquery.Selection) {
		for _, text := range applyPattern(readNode(node, rule.Attr), rule.Pattern) {
			values = append(values, splitText(text, rule.Split)...)
		}
	})
	return single(values)
}

func evaluateObjects(nodes *goquery.Selection, fields map[string]entity.Rule) any {
	var objects []any
	nodes.Each(func(_ int, node *goquery.Selection) {
		object := map[string]any{}
		for name, rule := range fields {
			if value := evaluate(node, rule); value != nil {
				object[name] = value
			}
		}
		if len(object) > 0 {
			objects = append(objects, object)
		}
	})
	if len(objects) == 0 {
		return nil
	}
	return objects
}

func readNode(node *goquery.Selection, attr string) string {
	if attr == "" {
		return clean(nodeText(node))
	}
	return clean(node.AttrOr(attr, ""))
}

func applyPattern(text, pattern string) []string {
	if text == "" {
		return nil
	}
	if pattern == "" {
		return []string{text}
	}
	expression, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	var matches []string
	for _, match := range expression.FindAllStringSubmatch(text, -1) {
		if value := clean(match[len(match)-1]); value != "" {
			matches = append(matches, value)
		}
	}
	return matches
}

func splitText(text, separator string) []any {
	if separator == "" {
		return []any{text}
	}
	var parts []any
	for part := range strings.SplitSeq(text, separator) {
		if part = clean(part); part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func single(values []any) any {
	switch len(values) {
	case 0:
		return nil
	case 1:
		return values[0]
	default:
		return values
	}
}
