package extract

import (
	"slices"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Sabbir185/crawling/entity"
)

type soldOut struct{}

func readStock(node *goquery.Selection, paths entity.StockPaths) any {
	data := decodeJSON(node.Text())
	names := collect(data, paths.Names)
	variantNames, variantIDs := collect(data, paths.VariantNames), collect(data, paths.VariantIDs)
	stockIDs, quantities := collect(data, paths.StockIDs), collect(data, paths.Quantities)
	if len(names) == 0 || len(variantNames) != len(variantIDs) || len(stockIDs) != len(quantities) {
		return nil
	}

	var inStock []string
	for i, id := range stockIDs {
		if count, err := strconv.Atoi(quantities[i]); err != nil || count <= 0 {
			continue
		}
		if variant := slices.Index(variantIDs, id); variant >= 0 {
			inStock = append(inStock, variantNames[variant])
		}
	}
	var available []any
	for _, name := range names {
		if slices.Contains(inStock, name) {
			available = append(available, name)
		}
	}
	if len(available) == 0 {
		return soldOut{}
	}
	return available
}

func collect(value any, path string) []string {
	if path == "" {
		return []string{toText(value)}
	}
	step, rest, _ := strings.Cut(path, ".")
	switch v := value.(type) {
	case map[string]any:
		return collect(v[step], rest)
	case []any:
		if index, err := strconv.Atoi(step); err == nil {
			if index >= len(v) {
				return []string{""}
			}
			return collect(v[index], rest)
		}
		var found []string
		for _, item := range v {
			found = append(found, collect(item, path)...)
		}
		return found
	default:
		return []string{""}
	}
}
