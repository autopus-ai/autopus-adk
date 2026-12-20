package experiment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
)

// DecodeEvidence rejects ambiguous observations before decoding known fields.
// A nil target checks structure and duplicate keys without binding a schema.
func DecodeEvidence(data []byte, target any) error {
	if err := rejectTypedDuplicateKeys(data, reflect.TypeOf(target)); err != nil {
		return err
	}
	if target == nil {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("invalid harness evidence schema")
	}
	return nil
}

func rejectTypedDuplicateKeys(data []byte, target reflect.Type) error {
	d := json.NewDecoder(bytes.NewReader(data))
	if err := scanHarnessJSON(d, 0, target); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("trailing harness evidence")
	}
	return nil
}
func scanHarnessJSON(d *json.Decoder, depth int, target reflect.Type) error {
	if depth > 32 {
		return fmt.Errorf("harness evidence nesting exceeds limit")
	}
	token, err := d.Token()
	if err != nil {
		return fmt.Errorf("invalid harness JSON")
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	for target != nil && target.Kind() == reflect.Pointer {
		target = target.Elem()
	}
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		var fields []reflect.StructField
		if target != nil && target.Kind() == reflect.Struct {
			fields = reflect.VisibleFields(target)
		}
		for d.More() {
			token, err := d.Token()
			if err != nil {
				return fmt.Errorf("invalid harness JSON")
			}
			key, ok := token.(string)
			// encoding/json matches struct fields case-insensitively. Map keys,
			// including model-specific metadata, retain their exact spelling.
			var child reflect.Type
			if target != nil && target.Kind() == reflect.Map {
				child = target.Elem()
			}
			for _, f := range fields {
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "" {
					name = f.Name
				}
				if f.IsExported() && name != "-" && strings.EqualFold(name, key) {
					key, child = name, f.Type
					break
				}
			}
			if !ok || seen[key] {
				return fmt.Errorf("duplicate or invalid harness JSON key")
			}
			seen[key] = true
			if err := scanHarnessJSON(d, depth+1, child); err != nil {
				return err
			}
		}
	case '[':
		var child reflect.Type
		if target != nil && (target.Kind() == reflect.Array || target.Kind() == reflect.Slice) {
			child = target.Elem()
		}
		for d.More() {
			if err := scanHarnessJSON(d, depth+1, child); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("invalid harness JSON delimiter")
	}
	_, err = d.Token()
	return err
}
