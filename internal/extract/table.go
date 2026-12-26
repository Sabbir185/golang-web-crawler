package extract

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
	"golang.org/x/text/width"
)

const (
	maxTableRows    = 200
	maxTableColumns = 60
)

var letterSize = regexp.MustCompile(`(?i)^(?:(?:us|uk|eu|jp|j|a|men'?s|women'?s)\s*/?\s*)?(?:\d{0,2}x{0,4}[sml]|x{1,4}l|\d{1,2}xl|one ?size|free|フリー|f)(?:\s*[(/].*)?$`)

type table struct {
	headers []string
	rows    [][]string
	sizes   bool
}

type grid struct {
	node  *html.Node
	cells [][]string
}

func readTables(root *goquery.Document) []table {
	var grids []grid
	root.Find("table").Each(func(_ int, node *goquery.Selection) {
		if node.Find("table").Length() == 0 {
			grids = append(grids, grid{node: node.Nodes[0], cells: readCells(node)})
		}
	})

	var tables []table
	for i := 0; i < len(grids); i++ {
		cells := grids[i].cells
		if i+1 < len(grids) && splitTable(grids[i], grids[i+1]) {
			cells = joinColumns(cells, grids[i+1].cells)
			i++
		}
		if parsed, ok := newTable(cells); ok {
			tables = append(tables, parsed)
		}
	}
	return tables
}

func readCells(node *goquery.Selection) [][]string {
	var cells [][]string
	node.Find("tr").EachWithBreak(func(_ int, row *goquery.Selection) bool {
		var line []string
		row.Children().Each(func(_ int, cell *goquery.Selection) {
			if len(line) < maxTableColumns {
				line = append(line, clean(nodeText(cell)))
			}
		})
		if len(line) > 0 {
			cells = append(cells, line)
		}
		return len(cells) < maxTableRows
	})
	return cells
}

func splitTable(left, right grid) bool {
	if len(left.cells) < 2 || len(left.cells) != len(right.cells) {
		return false
	}
	if len(right.cells[0]) < 2 && !mostly(column(left.cells, 0), isMeasurement) {
		return false
	}
	for _, row := range left.cells {
		if len(row) != 1 {
			return false
		}
	}
	return left.node.Parent == right.node.Parent ||
		left.node.Parent != nil && right.node.Parent != nil && left.node.Parent.Parent == right.node.Parent.Parent
}

func joinColumns(left, right [][]string) [][]string {
	joined := make([][]string, len(left))
	for i := range left {
		joined[i] = append([]string{left[i][0]}, right[i]...)
	}
	return joined
}

func newTable(cells [][]string) (table, bool) {
	if len(cells) < 2 || len(cells[0]) < 2 {
		return table{}, false
	}
	columns := len(cells[0])
	for i, row := range cells {
		for len(row) < columns {
			row = append(row, "")
		}
		cells[i] = row[:columns]
	}

	top, side := cells[0][1:], column(cells, 0)[1:]
	acrossTop, downSide := isSizeAxis(top, side), isSizeAxis(side, top)
	if isMeasurement(cells[0][0]) {
		acrossTop, downSide = false, false
	}
	if acrossTop && !downSide {
		cells = transpose(cells)
	}
	return table{headers: cells[0], rows: cells[1:], sizes: acrossTop || downSide}, true
}

func isSizeAxis(labels, others []string) bool {
	if mostly(others, isMeasurement) {
		return !mostly(labels, isMeasurement)
	}
	return mostly(labels, func(label string) bool {
		return letterSize.MatchString(strings.TrimSpace(width.Fold.String(label)))
	})
}

func mostly(labels []string, matches func(string) bool) bool {
	count := 0
	for _, label := range labels {
		if matches(label) {
			count++
		}
	}
	return count*2 > len(labels)
}

func column(cells [][]string, index int) []string {
	values := make([]string, len(cells))
	for i, row := range cells {
		values[i] = row[index]
	}
	return values
}

func transpose(cells [][]string) [][]string {
	turned := make([][]string, len(cells[0]))
	for i := range turned {
		turned[i] = column(cells, i)
	}
	return turned
}

func tableCandidates(tables []table) []candidate {
	var found []candidate
	for _, t := range tables {
		if t.sizes {
			found = append(found,
				candidate{names: []string{"sizechart"}, value: t},
				candidate{names: []string{"sizes"}, value: t.sizeNames()},
			)
			continue
		}
		if len(t.headers) > 2 {
			found = append(found, candidate{value: t})
		}
	}
	return found
}

func (t table) sizeNames() []any {
	names := make([]any, len(t.rows))
	for i, row := range t.rows {
		names[i] = row[0]
	}
	return names
}

func (t table) records() []map[string]any {
	records := make([]map[string]any, len(t.rows))
	for i, row := range t.rows {
		record := map[string]any{}
		for c, header := range t.headers {
			if header != "" && row[c] != "" {
				record[header] = row[c]
			}
		}
		if t.sizes {
			record["size"] = row[0]
			record["order"] = strconv.Itoa(i + 1)
		}
		records[i] = record
	}
	return records
}

func (t table) measurements(splitUnit bool) []map[string]any {
	var records []map[string]any
	for i, row := range t.rows {
		for c, header := range t.headers {
			if c == 0 || row[c] == "" {
				continue
			}
			value, unit := row[c], unitOf(row[c])
			if splitUnit && unit != "" {
				value = numberPattern.FindString(width.Fold.String(value))
			}
			records = append(records, map[string]any{
				"size":        row[0],
				"order":       strconv.Itoa(i + 1),
				"measurement": header,
				"name":        header,
				"value":       value,
				"unit":        unit,
			})
		}
	}
	return records
}
