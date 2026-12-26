package extract

import (
	"encoding/json"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/text/width"

	"github.com/Sabbir185/crawling/internal/shape"
)

var (
	invisible     = strings.NewReplacer("\x00", "", "\u200b", "", "\u200e", "", "\u200f", "")
	tagPattern    = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	numberPattern = regexp.MustCompile(`-?\d[\d.,]*`)
	rangePattern  = regexp.MustCompile(`^\d[\d.,]*\s*[a-zA-Z%]*\s*[〜~–-]\s*\d[\d.,]*\s*[a-zA-Z%]*$`)
	unitPattern   = regexp.MustCompile(`^\s*-?\d[\d.,]*\s*(cm|mm|m|in|inch|inches|kg|g|oz|lb|%)\s*$`)
	negativeWords = []string{"outofstock", "soldout", "unavailable", "discontinued", "在庫なし", "売り切れ", "品切れ"}
	positiveWords = []string{"instock", "available", "limitedavailability", "preorder", "backorder", "在庫あり"}
)

func toKind(value any, kind shape.Kind, base *url.URL) any {
	text := toText(value)
	if text == "" {
		return nil
	}
	switch kind {
	case shape.Number:
		return toNumber(text)
	case shape.Boolean:
		return toBoolean(text)
	case shape.URL:
		return toURL(text, base)
	default:
		return text
	}
}

func toText(value any) string {
	switch v := value.(type) {
	case string:
		return clean(tagPattern.ReplaceAllString(v, " "))
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	case []any:
		for _, item := range v {
			if text := toText(item); text != "" {
				return text
			}
		}
	case map[string]any:
		for _, key := range []string{"name", "value", "url", "contentUrl", "@id"} {
			if text := toText(v[key]); text != "" {
				return text
			}
		}
	}
	return ""
}

func toNumber(text string) any {
	folded := width.Fold.String(text)
	if rangePattern.MatchString(folded) || letterSize.MatchString(folded) {
		return text
	}
	match := numberPattern.FindString(folded)
	match = strings.TrimRight(match, ".,")
	if match == "" {
		return nil
	}
	number, err := strconv.ParseFloat(plainDecimal(match), 64)
	if err != nil || math.IsInf(number, 0) {
		return nil
	}
	return number
}

func plainDecimal(number string) string {
	comma, dot := strings.LastIndex(number, ","), strings.LastIndex(number, ".")
	decimalComma := comma > dot && dot >= 0
	if dot < 0 && strings.Count(number, ",") == 1 {
		decimalComma = len(number)-comma-1 != 3
	}
	if decimalComma {
		return strings.Replace(strings.ReplaceAll(number, ".", ""), ",", ".", 1)
	}
	number = strings.ReplaceAll(number, ",", "")
	if strings.Count(number, ".") > 1 {
		return strings.ReplaceAll(number, ".", "")
	}
	return number
}

func toBoolean(text string) any {
	key := normalize(text)
	switch key {
	case "true", "yes", "1", "はい", "あり":
		return true
	case "false", "no", "0", "いいえ", "なし":
		return false
	}
	for _, word := range negativeWords {
		if strings.Contains(key, word) {
			return false
		}
	}
	for _, word := range positiveWords {
		if strings.Contains(key, word) {
			return true
		}
	}
	return nil
}

func toURL(text string, base *url.URL) any {
	reference, err := url.Parse(text)
	if err != nil || strings.ContainsAny(text, " <>") {
		return nil
	}
	resolved := base.ResolveReference(reference)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return nil
	}
	return resolved.String()
}

func unitOf(text string) string {
	match := unitPattern.FindStringSubmatch(strings.ToLower(width.Fold.String(text)))
	if match == nil {
		return ""
	}
	return match[1]
}

func clean(text string) string {
	return strings.Join(strings.Fields(invisible.Replace(text)), " ")
}
