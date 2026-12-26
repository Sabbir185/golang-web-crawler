package shape

import (
	"bytes"
	"encoding/json"
)

type Record map[string]any

func (s Shape) Encode(record Record) (json.RawMessage, error) {
	var buffer bytes.Buffer
	if err := writeObject(&buffer, s, record); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func writeObject(buffer *bytes.Buffer, fields []Field, record Record) error {
	buffer.WriteByte('{')
	first := true
	for _, field := range fields {
		value := record[field.Name]
		if isEmpty(value) {
			continue
		}
		if !first {
			buffer.WriteByte(',')
		}
		first = false
		if err := writeJSON(buffer, field.Name); err != nil {
			return err
		}
		buffer.WriteByte(':')
		if err := writeField(buffer, field, value); err != nil {
			return err
		}
	}
	buffer.WriteByte('}')
	return nil
}

func writeField(buffer *bytes.Buffer, field Field, value any) error {
	switch v := value.(type) {
	case Record:
		return writeObject(buffer, field.Fields, v)
	case []Record:
		return writeRows(buffer, field.Fields, v)
	default:
		return writeJSON(buffer, value)
	}
}

func writeRows(buffer *bytes.Buffer, fields []Field, rows []Record) error {
	buffer.WriteByte('[')
	first := true
	for _, row := range rows {
		if isEmpty(row) {
			continue
		}
		if !first {
			buffer.WriteByte(',')
		}
		first = false
		if err := writeObject(buffer, fields, row); err != nil {
			return err
		}
	}
	buffer.WriteByte(']')
	return nil
}

func isEmpty(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	case Record:
		for _, child := range v {
			if !isEmpty(child) {
				return false
			}
		}
		return true
	case []Record:
		for _, row := range v {
			if !isEmpty(row) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func writeJSON(buffer *bytes.Buffer, value any) error {
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return err
	}
	buffer.Truncate(buffer.Len() - 1)
	return nil
}
