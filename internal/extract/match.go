package extract

import (
	"slices"

	"github.com/Sabbir185/crawling/internal/shape"
)

const minTableMatch = 2

var (
	wrapperNames = []string{"price", "rating", "product", "item", "details", "info", "attributes", "specs", "specifications"}
	linkNames    = []string{"image", "url"}
)

func (d *Document) Extract(target shape.Shape) (shape.Record, []string) {
	record := shape.Record{}
	missing := []string{}
	for _, field := range target {
		d.fill(record, field, "", "", &missing)
	}
	return record, append(missing, dropRepeatedPrice(target, record)...)
}

func dropRepeatedPrice(target shape.Shape, record shape.Record) []string {
	named := func(name string) string {
		for _, field := range target {
			if field.Kind == shape.Number && canonical(field.Name) == name {
				return field.Name
			}
		}
		return ""
	}
	price, original := named("price"), named("originalprice")
	if record[original] == nil || record[original] != record[price] {
		return nil
	}
	delete(record, original)
	return []string{original}
}

func (d *Document) fill(record shape.Record, field shape.Field, parent, prefix string, missing *[]string) {
	path := prefix + field.Name
	if field.Kind == shape.Object && !field.List {
		child := shape.Record{}
		for _, inner := range field.Fields {
			d.fill(child, inner, field.Name, path+".", missing)
		}
		if len(child) > 0 {
			record[field.Name] = child
		}
		return
	}

	value := d.search(field, parent)
	if value == nil {
		*missing = append(*missing, path)
		return
	}
	record[field.Name] = value
}

func (d *Document) search(field shape.Field, parent string) any {
	for _, name := range searchNames(field.Name, parent) {
		for _, found := range d.byName(name) {
			if _, none := found.(soldOut); none {
				return nil
			}
			if value := d.convert(found, field); value != nil {
				return value
			}
		}
	}
	if field.Kind == shape.Object {
		return d.searchTables(field)
	}
	return nil
}

func searchNames(name, parent string) []string {
	if parent == "" {
		return []string{canonical(name)}
	}
	names := []string{canonical(parent + name), canonical(name + parent)}
	if slices.Contains(wrapperNames, canonical(parent)) {
		names = append(names, canonical(name))
	}
	return names
}

func (d *Document) searchTables(field shape.Field) any {
	for _, found := range d.candidates {
		if t, ok := found.value.(table); ok && matchedColumns(t, field.Fields) >= minTableMatch {
			if records := d.objects(t, field.Fields); len(records) > 0 {
				return records
			}
		}
	}
	return nil
}

func matchedColumns(t table, fields []shape.Field) int {
	matched := 0
	for _, field := range fields {
		if slices.ContainsFunc(t.headers, func(header string) bool { return canonical(header) == canonical(field.Name) }) {
			matched++
		}
	}
	return matched
}

func (d *Document) convert(value any, field shape.Field) any {
	if value == nil {
		return nil
	}
	if field.Kind == shape.Object {
		if records := d.objects(value, field.Fields); len(records) > 0 {
			return records
		}
		return nil
	}
	if _, tabular := value.(table); tabular {
		return nil
	}
	if !field.List {
		return toKind(value, kindOf(field), d.base)
	}

	items, isList := value.([]any)
	if !isList {
		items = []any{value}
	}
	var values []any
	for _, item := range items {
		if converted := toKind(item, kindOf(field), d.base); converted != nil && !slices.Contains(values, converted) {
			values = append(values, converted)
		}
	}
	if len(values) == 0 {
		return nil
	}
	return values
}

func kindOf(field shape.Field) shape.Kind {
	if field.Kind == shape.Text && slices.Contains(linkNames, canonical(field.Name)) {
		return shape.URL
	}
	return field.Kind
}

func (d *Document) objects(value any, fields []shape.Field) []shape.Record {
	var records []shape.Record
	for _, source := range sourceObjects(value, fields) {
		inner := &Document{root: d.root, base: d.base, candidates: flatten(source, "", 0)}
		record, missing := inner.Extract(fields)
		if len(missing) < len(shape.Shape(fields).Paths()) {
			records = append(records, record)
		}
	}
	return records
}

func sourceObjects(value any, fields []shape.Field) []map[string]any {
	switch v := value.(type) {
	case table:
		if hasField(fields, "value") && (hasField(fields, "measurement") || hasField(fields, "name")) {
			return v.measurements(hasField(fields, "unit"))
		}
		return v.records()
	case map[string]any:
		return []map[string]any{v}
	case []any:
		var objects []map[string]any
		for _, item := range v {
			if object, ok := item.(map[string]any); ok {
				objects = append(objects, object)
			}
		}
		return objects
	default:
		return nil
	}
}

func KeyField(target shape.Shape) string {
	for _, wanted := range []string{"sku", "name"} {
		for _, field := range target {
			if canonical(field.Name) == wanted && field.Kind != shape.Object && !field.List {
				return field.Name
			}
		}
	}
	return ""
}

func hasField(fields []shape.Field, name string) bool {
	return slices.ContainsFunc(fields, func(field shape.Field) bool { return canonical(field.Name) == name })
}
