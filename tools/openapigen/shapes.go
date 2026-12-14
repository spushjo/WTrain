package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/spushjo/wtrain/internal/web"
)

type kind int

const (
	kString kind = iota
	kInteger
	kNumber
	kBoolean
	kArray
	kRecord
	kRef
)

// expr is a field type in the vocabulary that JSON Schema, TypeScript and Zod all share.
type expr struct {
	kind     kind
	elem     *expr
	ref      string
	nullable bool
}

type field struct {
	name    string
	expr    expr
	example any
}

type shape struct {
	name   string
	fields []field
}

// collector gathers the named structs the routes reach, each after the shapes it uses.
type collector struct {
	shapes []shape
	seen   map[string]bool
}

func (c *collector) top(r web.Route, role string, v any) error {
	if v == nil {
		return nil
	}
	t := reflect.TypeOf(v)
	if t.Kind() != reflect.Struct || t.Name() == "" {
		return fmt.Errorf("%s %s: %s %s is not a named struct", r.Method, r.Path, role, t)
	}
	return c.shape(t)
}

func (c *collector) shape(t reflect.Type) error {
	if c.seen[t.Name()] {
		return nil
	}
	c.seen[t.Name()] = true
	s := shape{name: t.Name()}
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch {
		case name == "-":
			continue
		case f.Anonymous:
			return fmt.Errorf("%s.%s: embedded struct cannot be expressed; name the field", t.Name(), f.Name)
		case name == "":
			return fmt.Errorf("%s.%s: field has no json tag", t.Name(), f.Name)
		}
		where := t.Name() + "." + name
		e, err := c.express(f.Type, where)
		if err != nil {
			return err
		}
		fl := field{name: name, expr: e}
		if raw, ok := f.Tag.Lookup("example"); ok {
			if fl.example, err = parseExample(raw, e); err != nil {
				return fmt.Errorf("%s: %w", where, err)
			}
		}
		s.fields = append(s.fields, fl)
	}
	c.shapes = append(c.shapes, s)
	return nil
}

func (c *collector) express(t reflect.Type, where string) (expr, error) {
	switch t.Kind() {
	case reflect.Pointer:
		e, err := c.express(t.Elem(), where)
		e.nullable = true
		return e, err
	case reflect.String:
		return expr{kind: kString}, nil
	case reflect.Bool:
		return expr{kind: kBoolean}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return expr{kind: kInteger}, nil
	case reflect.Float32, reflect.Float64:
		return expr{kind: kNumber}, nil
	case reflect.Slice, reflect.Array:
		elem, err := c.express(t.Elem(), where)
		return expr{kind: kArray, elem: &elem}, err
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return expr{}, fmt.Errorf("%s: map with %s keys cannot be expressed; use string keys", where, t.Key())
		}
		elem, err := c.express(t.Elem(), where)
		return expr{kind: kRecord, elem: &elem}, err
	case reflect.Struct:
		if t.Name() == "" {
			return expr{}, fmt.Errorf("%s: anonymous struct cannot be expressed; declare a named type", where)
		}
		return expr{kind: kRef, ref: t.Name()}, c.shape(t)
	case reflect.Interface:
		return expr{}, fmt.Errorf("%s: interface type %s cannot be expressed", where, t)
	default:
		return expr{}, fmt.Errorf("%s: %s cannot be expressed", where, t)
	}
}

// parseExample turns an example tag into the JSON value of the field's type.
func parseExample(raw string, e expr) (any, error) {
	var (
		v   any
		err error
	)
	switch e.kind {
	case kString:
		v = raw
	case kInteger:
		v, err = strconv.ParseInt(raw, 10, 64)
	case kNumber:
		v, err = strconv.ParseFloat(raw, 64)
	case kBoolean:
		v, err = strconv.ParseBool(raw)
	default:
		err = fmt.Errorf("example tags are for scalars")
	}
	if err != nil {
		return nil, fmt.Errorf("example %q does not fit the field: %w", raw, err)
	}
	return v, nil
}
