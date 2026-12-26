package extract

import (
	"regexp"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/text/width"
)

const (
	maxOfferNodes = 400
	maxOfferText  = 40
	currencySign  = `(?:\p{Sc}|[A-Z]{1,3}\$|USD|EUR|GBP|JPY|CNY|INR|BDT|SAR|AED|QAR|KWD|CAD|AUD|SGD|MYR|KRW|TRY|CHF|SEK|NOK|DKK|Tk\.?|Rs\.?|円|元|원|zł|kr)`
	amount        = `\d[\d.,' ]*`
)

var (
	pricePattern = regexp.MustCompile(`^(?:(` + currencySign + `)\s*` + amount + `|` + amount + `\s*(` + currencySign + `))(?:\s*[（(].{1,8}[)）])?$`)
	stockLabels  = map[string]string{
		"instock": "true", "available": "true", "在庫あり": "true",
		"outofstock": "false", "soldout": "false", "unavailable": "false", "在庫なし": "false", "売り切れ": "false",
	}
)

func offerCandidates(root *goquery.Document) []candidate {
	heading := root.Find("h1").Not("header h1").First()
	if heading.Length() == 0 {
		return nil
	}
	var found []candidate
	var price, stock bool
	visited := 0
	for node := heading.Nodes[0]; node != nil && visited < maxOfferNodes && !(price && stock); node = following(node) {
		if node.Type != html.ElementNode {
			continue
		}
		visited++
		text := shortText(root, node)
		if text == "" {
			continue
		}
		if match := pricePattern.FindStringSubmatch(width.Fold.String(text)); match != nil && !price {
			price = true
			found = append(found,
				candidate{names: []string{"price"}, value: text},
				candidate{names: []string{"currency"}, value: match[1] + match[2]},
			)
		}
		if state := stockLabels[normalize(text)]; state != "" && !stock {
			stock = true
			found = append(found, candidate{names: []string{"availability"}, value: state})
		}
	}
	return found
}

func shortText(root *goquery.Document, node *html.Node) string {
	if hiddenElements[node.DataAtom] || node.Data == "del" || node.Data == "s" {
		return ""
	}
	text := clean(nodeText(root.FindNodes(node)))
	if len([]rune(text)) > maxOfferText {
		return ""
	}
	return text
}

func following(node *html.Node) *html.Node {
	if node.FirstChild != nil {
		return node.FirstChild
	}
	for node != nil && node.NextSibling == nil {
		node = node.Parent
	}
	if node == nil {
		return nil
	}
	return node.NextSibling
}
