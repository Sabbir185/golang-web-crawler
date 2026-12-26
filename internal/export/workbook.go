package export

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/Sabbir185/crawling/internal/extract"
	"github.com/Sabbir185/crawling/internal/shape"
)

const (
	itemsSheet    = "Items"
	sourcesSheet  = "Sources"
	reportSheet   = "Report"
	maxSheetName  = 31
	maxCellLength = 32_767
	columnWidth   = 22
	workbookType  = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

type sheet struct {
	name   string
	header []string
	rows   [][]any
}

type column struct {
	title string
	path  []string
}

type childSheet struct {
	path    []string
	columns []column
	sheet   *sheet
}

func buildWorkbook(report *Report) (*File, error) {
	sheets, err := reportSheets(report)
	if err != nil {
		return nil, err
	}
	file := excelize.NewFile()
	for i, content := range sheets {
		if err := writeSheet(file, i, content); err != nil {
			file.Close()
			return nil, fmt.Errorf("write sheet %s: %w", content.name, err)
		}
	}
	return &File{
		Name:        fileName(report, XLSX),
		ContentType: workbookType,
		close:       file.Close,
		write:       func(w io.Writer) error { return file.Write(w) },
	}, nil
}

func reportSheets(report *Report) ([]*sheet, error) {
	columns := scalarColumns(report.Shape, nil, false)
	key := extract.KeyField(report.Shape)
	items := &sheet{name: itemsSheet, header: append(append([]string{"item_no"}, titles(columns)...), "source_page", "fetched_at")}
	names := []string{itemsSheet, sourcesSheet, reportSheet}
	children := childSheets(report.Shape, nil, key, &names)

	for i, item := range report.Items {
		var data map[string]any
		if err := json.Unmarshal(item.Data, &data); err != nil {
			return nil, fmt.Errorf("item %d data: %w", item.ID, err)
		}
		number := i + 1
		row := append([]any{number}, values(data, columns)...)
		items.rows = append(items.rows, append(row, item.URL, formatTime(item.FetchedAt)))

		for _, child := range children {
			list, _ := lookup(data, child.path).([]any)
			for _, entry := range list {
				object, _ := entry.(map[string]any)
				line := []any{number}
				if key != "" {
					line = append(line, cell(data[key]))
				}
				child.sheet.rows = append(child.sheet.rows, append(line, values(object, child.columns)...))
			}
		}
	}

	sheets := []*sheet{withoutEmptyColumns(items)}
	for _, child := range children {
		if len(child.sheet.rows) > 0 {
			sheets = append(sheets, withoutEmptyColumns(child.sheet))
		}
	}
	return append(sheets, sourcesOf(report), summaryOf(report)), nil
}

func withoutEmptyColumns(full *sheet) *sheet {
	var used []int
	for i := range full.header {
		if slices.ContainsFunc(full.rows, func(row []any) bool { return row[i] != nil && row[i] != "" }) {
			used = append(used, i)
		}
	}
	compact := &sheet{name: full.name, rows: make([][]any, len(full.rows))}
	for _, i := range used {
		compact.header = append(compact.header, full.header[i])
		for number, row := range full.rows {
			compact.rows[number] = append(compact.rows[number], row[i])
		}
	}
	return compact
}

func scalarColumns(fields []shape.Field, prefix []string, nested bool) []column {
	var columns []column
	for _, field := range fields {
		path := append(slices.Clone(prefix), field.Name)
		switch {
		case field.Kind != shape.Object:
			columns = append(columns, column{title: strings.Join(path, "."), path: path})
		case !field.List:
			columns = append(columns, scalarColumns(field.Fields, path, nested)...)
		case nested:
			columns = append(columns, column{title: strings.Join(path, "."), path: path})
		}
	}
	return columns
}

func childSheets(fields []shape.Field, prefix []string, key string, names *[]string) []childSheet {
	var children []childSheet
	for _, field := range fields {
		if field.Kind != shape.Object {
			continue
		}
		path := append(slices.Clone(prefix), field.Name)
		if !field.List {
			children = append(children, childSheets(field.Fields, path, key, names)...)
			continue
		}
		columns := scalarColumns(field.Fields, nil, true)
		header := []string{"item_no"}
		if key != "" {
			header = append(header, "item."+key)
		}
		name := sheetName(strings.Join(path, "."), names)
		children = append(children, childSheet{
			path:    path,
			columns: columns,
			sheet:   &sheet{name: name, header: append(header, titles(columns)...)},
		})
	}
	return children
}

func sheetName(name string, used *[]string) string {
	name = strings.Trim(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return ' '
		}
		return r
	}, name), " '")
	base := []rune(name)
	unique := string(base[:min(len(base), maxSheetName)])
	for i := 2; slices.ContainsFunc(*used, func(other string) bool { return strings.EqualFold(other, unique) }); i++ {
		suffix := fmt.Sprintf(" %d", i)
		unique = string(base[:min(len(base), maxSheetName-len(suffix))]) + suffix
	}
	*used = append(*used, unique)
	return unique
}

func titles(columns []column) []string {
	names := make([]string, len(columns))
	for i, c := range columns {
		names[i] = c.title
	}
	return names
}

func values(data map[string]any, columns []column) []any {
	row := make([]any, len(columns))
	for i, c := range columns {
		row[i] = cell(lookup(data, c.path))
	}
	return row
}

func lookup(data map[string]any, path []string) any {
	var current any = data
	for _, name := range path {
		object, _ := current.(map[string]any)
		current = object[name]
	}
	return current
}

func cell(value any) any {
	switch v := value.(type) {
	case nil, float64, bool:
		return v
	case string:
		return limitText(v)
	case []any:
		texts := make([]string, len(v))
		for i, item := range v {
			texts[i] = fmt.Sprint(item)
		}
		return limitText(strings.Join(texts, ", "))
	default:
		encoded, _ := json.Marshal(v)
		return limitText(string(encoded))
	}
}

func limitText(text string) string {
	if runes := []rune(text); len(runes) > maxCellLength {
		return string(runes[:maxCellLength])
	}
	return text
}

func sourcesOf(report *Report) *sheet {
	job := report.Job
	return &sheet{
		name:   sourcesSheet,
		header: []string{"requested_url", "source_name", "source_url", "alternative_used", "block_reason", "created_at"},
		rows: [][]any{{
			job.ReferenceURL, job.SourceName, job.SourceURL, job.AlternativeUsed, job.BlockReason, formatTime(&job.CreatedAt),
		}},
	}
}

func summaryOf(report *Report) *sheet {
	summary := &sheet{name: reportSheet, header: []string{"what", "result"}, rows: [][]any{
		{"Requested items", report.Job.ItemLimit},
		{"Saved items", len(report.Items)},
		{"Failed pages", len(report.Failed)},
	}}
	missing := map[string]int{}
	for _, item := range report.Items {
		for _, field := range item.MissingFields {
			missing[field]++
		}
	}
	for _, path := range report.Shape.Paths() {
		if found := len(report.Items) - missing[path]; found > 0 || !report.Job.AutoShape {
			summary.rows = append(summary.rows, []any{"Field: " + path, fmt.Sprintf("%d of %d items", found, len(report.Items))})
		}
	}
	for _, item := range report.Failed {
		summary.rows = append(summary.rows, []any{"Failed: " + item.URL, item.Error})
	}
	return summary
}

func writeSheet(file *excelize.File, index int, content *sheet) error {
	if index == 0 {
		if err := file.SetSheetName("Sheet1", content.name); err != nil {
			return err
		}
	} else if _, err := file.NewSheet(content.name); err != nil {
		return err
	}
	style, err := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F2937"}},
	})
	if err != nil {
		return err
	}
	stream, err := file.NewStreamWriter(content.name)
	if err != nil {
		return err
	}
	if err := stream.SetColWidth(1, len(content.header), columnWidth); err != nil {
		return err
	}
	if err := stream.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	header := make([]any, len(content.header))
	for i, title := range content.header {
		header[i] = excelize.Cell{StyleID: style, Value: title}
	}
	if err := stream.SetRow("A1", header); err != nil {
		return err
	}
	for i, row := range content.rows {
		if err := stream.SetRow(fmt.Sprintf("A%d", i+2), row); err != nil {
			return err
		}
	}
	return stream.Flush()
}
