// se:template se/go-package 1.0.0

// Package jsonorder reads JSON as Python's json.loads does, each object's keys in their order: the
// one decoder of SE's components that keep a JSON object's order (render/pyjson's Object, the
// public check's islands), each with its own object type.
package jsonorder

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Decode reads the one JSON value of text: an object through newObject and set, its keys in their
// order, an array as []any, a number as json.Number, a string, a bool or nil; an error where it
// is no JSON or holds more than one value.
func Decode[O any](text string, newObject func() O, set func(O, string, any) O) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	value, err := decode(decoder, newObject, set)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("extra data after the JSON value")
	}
	return value, nil
}

func decode[O any](d *json.Decoder, newObject func() O, set func(O, string, any) O) (any, error) {
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}
	switch delim {
	case '{':
		object := newObject()
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return nil, err
			}
			value, err := decode(d, newObject, set)
			if err != nil {
				return nil, err
			}
			object = set(object, key.(string), value)
		}
		_, err := d.Token()
		return object, err
	case '[':
		list := []any{}
		for d.More() {
			value, err := decode(d, newObject, set)
			if err != nil {
				return nil, err
			}
			list = append(list, value)
		}
		_, err := d.Token()
		return list, err
	}
	return nil, fmt.Errorf("unexpected %v", delim)
}
