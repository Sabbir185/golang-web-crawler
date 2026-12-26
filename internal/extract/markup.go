package extract

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	chrome             = "nav, header, footer, aside, script, style, noscript, template, form, [class*=review], [id*=review]"
	maxClassTextLength = 300
	maxLabelParts      = 2
)

var (
	labelPattern  = regexp.MustCompile(`^([^:：]{1,30})[:：]\s*(\S.{0,300})$`)
	choicePattern = regexp.MustCompile(`(?i)未選択|選択してください|please select|choose an option`)
	letterPattern = regexp.MustCompile(`\p{L}`)
	tokenPattern  = regexp.MustCompile(`[-_]+`)
	metaNames     = map[string]string{
		"og:title":               "name",
		"twitter:title":          "name",
		"og:description":         "description",
		"description":            "description",
		"og:image":               "image",
		"og:url":                 "url",
		"product:price:amount":   "price",
		"og:price:amount":        "price",
		"product:price:currency": "currency",
		"og:price:currency":      "currency",
		"product:brand":          "brand",
		"product:availability":   "availability",
		"article:published_time": "date",
		"article:author":         "author",
		"article:section":        "category",
		"author":                 "author",
		"keywords":               "keywords",
	}
	blockElements = map[atom.Atom]bool{
		atom.Address: true, atom.Article: true, atom.Br: true, atom.Dd: true, atom.Div: true, atom.Dl: true,
		atom.Dt: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
		atom.Li: true, atom.Ol: true, atom.P: true, atom.Section: true, atom.Table: true, atom.Td: true,
		atom.Th: true, atom.Tr: true, atom.Ul: true,
	}
	hiddenElements = map[atom.Atom]bool{
		atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Template: true,
	}
)

func nodeText(selection *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range selection.Nodes {
		writeText(&builder, node)
	}
	return builder.String()
}

func writeText(builder *strings.Builder, node *html.Node) {
	if node.Type == html.TextNode {
		builder.WriteString(strings.ReplaceAll(node.Data, "\n", " "))
		return
	}
	if hiddenElements[node.DataAtom] {
		return
	}
	block := blockElements[node.DataAtom]
	if block {
		builder.WriteByte('\n')
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		writeText(builder, child)
	}
	if block {
		builder.WriteByte('\n')
	}
}

func labelCandidates(root *goquery.Document) []candidate {
	var found []candidate
	add := func(label, value string) {
		label, value = clean(label), clean(value)
		if label != "" && value != "" && letterPattern.MatchString(label) && !choicePattern.MatchString(value) {
			found = append(found, candidate{names: []string{canonical(label)}, value: value})
		}
	}

	root.Find("dt").Each(func(_ int, term *goquery.Selection) {
		add(nodeText(term), nodeText(term.NextFiltered("dd")))
	})
	root.Find("tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.Children()
		if cells.Length() == 2 && cells.First().Is("th") {
			add(nodeText(cells.First()), nodeText(cells.Last()))
		}
	})

	content := root.Find("body").Clone()
	content.Find(chrome).Remove()
	content.Find("span, p, li, div, td, strong, b, dt").Each(func(_ int, node *goquery.Selection) {
		if node.Children().Length() > maxLabelParts {
			return
		}
		if match := labelPattern.FindStringSubmatch(clean(nodeText(node))); match != nil && !strings.HasPrefix(match[2], "//") {
			add(match[1], match[2])
		}
	})
	for line := range strings.SplitSeq(nodeText(content), "\n") {
		if match := labelPattern.FindStringSubmatch(clean(line)); match != nil && !strings.HasPrefix(match[2], "//") {
			add(match[1], match[2])
		}
	}
	return found
}

func headingCandidates(root *goquery.Document) []candidate {
	var found []candidate
	heading := clean(nodeText(root.Find("h1").Not("header h1").First()))
	if heading != "" {
		found = append(found, candidate{names: []string{"name"}, value: heading})
	}
	trail := root.Find("[class*=breadcrumb], [id*=breadcrumb], [aria-label=breadcrumb], [aria-label=Breadcrumb]").First()
	var names []any
	trail.Find("li, a").Each(func(_ int, step *goquery.Selection) {
		if step.Is("li") || step.ParentsFiltered("li").Length() == 0 {
			if name := strings.Trim(clean(nodeText(step)), " />›»"); name != "" {
				names = append(names, name)
			}
		}
	})
	if len(names) > 0 {
		found = append(found, candidate{names: []string{"breadcrumb"}, value: names})
	}
	if heading != "" && len(names) > 1 && names[len(names)-1] == any(heading) {
		names = names[:len(names)-1]
	}
	if len(names) > 1 {
		found = append(found, candidate{names: []string{"category"}, value: names[len(names)-1]})
	}
	return found
}

func classCandidates(root *goquery.Document) []candidate {
	var exact, partial []candidate
	seen := map[string]bool{}
	root.Find("body [class], body [id]").Each(func(_ int, node *goquery.Selection) {
		if node.Closest(chrome).Length() > 0 {
			return
		}
		tokens := strings.Fields(node.AttrOr("class", "") + " " + node.AttrOr("id", ""))
		for _, token := range tokens {
			if seen[token] {
				continue
			}
			name, whole := tokenName(token)
			if name == "" {
				continue
			}
			text := clean(nodeText(node))
			if text == "" || canonical(text) == name || len([]rune(text)) > maxClassTextLength {
				continue
			}
			seen[token] = true
			match := candidate{names: []string{name}, value: text}
			if whole {
				exact = append(exact, match)
			} else {
				partial = append(partial, match)
			}
		}
	})
	return append(exact, partial...)
}

func tokenName(token string) (name string, whole bool) {
	if group, known := aliases[normalize(token)]; known {
		return group, true
	}
	for _, part := range tokenPattern.Split(token, -1) {
		if group, known := aliases[normalize(part)]; known {
			return group, false
		}
	}
	return "", false
}

func metaCandidates(root *goquery.Document) []candidate {
	var found []candidate
	root.Find("meta[content]").Each(func(_ int, meta *goquery.Selection) {
		property := strings.ToLower(meta.AttrOr("property", meta.AttrOr("name", "")))
		if name, known := metaNames[property]; known {
			found = append(found, candidate{names: []string{name}, value: clean(meta.AttrOr("content", ""))})
		}
	})
	return found
}

func fallbackCandidates(root *goquery.Document) []candidate {
	var found []candidate
	if title := clean(root.Find("head title").First().Text()); title != "" {
		found = append(found, candidate{names: []string{"name"}, value: title})
	}
	root.Find("body img").EachWithBreak(func(_ int, image *goquery.Selection) bool {
		address := image.AttrOr("data-src", image.AttrOr("src", ""))
		if address == "" || strings.HasPrefix(address, "data:") || image.Closest(chrome).Length() > 0 {
			return true
		}
		found = append(found, candidate{names: []string{"image"}, value: address})
		return false
	})
	return found
}
