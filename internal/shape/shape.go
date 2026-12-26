package shape

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Kind string

const (
	Text    Kind = "text"
	Number  Kind = "number"
	Boolean Kind = "boolean"
	URL     Kind = "url"
	Object  Kind = "object"
)

const (
	maxDepth  = 4
	maxFields = 100
	maxSize   = 64 << 10
)

type Field struct {
	Name   string
	Kind   Kind
	List   bool
	Fields []Field
}

type Shape []Field

func Parse(raw json.RawMessage) (Shape, error) {
	if len(raw) > maxSize {
		return nil, fmt.Errorf("the data shape is larger than %d KB", maxSize>>10)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	field, err := readValue(decoder, 0)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("only one JSON object is allowed")
	}
	if field.Kind != Object {
		return nil, errors.New("the data shape must be a JSON object")
	}
	if total := count(field.Fields); total > maxFields {
		return nil, fmt.Errorf("the data shape has %d fields, the maximum is %d", total, maxFields)
	}
	return field.Fields, nil
}

func (s Shape) Paths() []string {
	var paths []string
	for _, field := range s {
		if field.Kind == Object && !field.List {
			for _, child := range Shape(field.Fields).Paths() {
				paths = append(paths, field.Name+"."+child)
			}
			continue
		}
		paths = append(paths, field.Name)
	}
	return paths
}

func readValue(decoder *json.Decoder, depth int) (Field, error) {
	if depth > maxDepth {
		return Field{}, fmt.Errorf("the data shape is nested deeper than %d levels", maxDepth)
	}
	token, err := decoder.Token()
	if err != nil {
		return Field{}, errors.New("the data shape is not valid JSON")
	}

	switch value := token.(type) {
	case json.Delim:
		if value == '[' {
			return readList(decoder, depth)
		}
		return readObject(decoder, depth)
	case json.Number:
		return Field{Kind: Number}, nil
	case bool:
		return Field{Kind: Boolean}, nil
	case string:
		return Field{Kind: textKind(value)}, nil
	default:
		return Field{Kind: Text}, nil
	}
}

func readList(decoder *json.Decoder, depth int) (Field, error) {
	item := Field{Kind: Text}
	for first := true; decoder.More(); first = false {
		value, err := readValue(decoder, depth+1)
		if err != nil {
			return Field{}, err
		}
		if value.List {
			return Field{}, errors.New("a list directly inside another list is not supported")
		}
		if first {
			item = value
		}
	}
	if _, err := decoder.Token(); err != nil {
		return Field{}, errors.New("the data shape is not valid JSON")
	}
	item.List = depth > 0
	return item, nil
}

func readObject(decoder *json.Decoder, depth int) (Field, error) {
	object := Field{Kind: Object}
	seen := map[string]bool{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return Field{}, errors.New("the data shape is not valid JSON")
		}
		name, _ := token.(string)
		if name = strings.TrimSpace(name); name == "" {
			return Field{}, errors.New("every field in the data shape needs a name")
		}
		if seen[name] {
			return Field{}, fmt.Errorf("the field %q appears twice in the data shape", name)
		}
		seen[name] = true

		field, err := readValue(decoder, depth+1)
		if err != nil {
			return Field{}, err
		}
		field.Name = name
		object.Fields = append(object.Fields, field)
	}
	if _, err := decoder.Token(); err != nil {
		return Field{}, errors.New("the data shape is not valid JSON")
	}
	if len(object.Fields) == 0 {
		return Field{}, errors.New("the data shape must have at least one field")
	}
	return object, nil
}

func textKind(sample string) Kind {
	if strings.HasPrefix(sample, "http://") || strings.HasPrefix(sample, "https://") {
		return URL
	}
	return Text
}

func count(fields []Field) int {
	total := len(fields)
	for _, field := range fields {
		total += count(field.Fields)
	}
	return total
}
