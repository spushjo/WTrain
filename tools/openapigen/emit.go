package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

type document struct {
	// JSON has no comments, so the DO NOT EDIT line is the first member (an OpenAPI extension).
	Generated  string                          `json:"x-generated"`
	OpenAPI    string                          `json:"openapi"`
	Info       info                            `json:"info"`
	Servers    []server                        `json:"servers"`
	Paths      map[string]map[string]operation `json:"paths"`
	Components components                      `json:"components"`
}

type info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type server struct {
	URL         string `json:"url"`
	Description string `json:"description"`
}

type operation struct {
	Summary     string                `json:"summary"`
	Security    []map[string][]string `json:"security"`
	Parameters  []parameter           `json:"parameters,omitempty"`
	RequestBody *body                 `json:"requestBody,omitempty"`
	Responses   map[string]response   `json:"responses"`
}

type parameter struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
	Schema   schema `json:"schema"`
}

type body struct {
	Required bool                 `json:"required"`
	Content  map[string]mediaType `json:"content"`
}

type response struct {
	Description string               `json:"description"`
	Content     map[string]mediaType `json:"content,omitempty"`
}

type mediaType struct {
	Schema schema `json:"schema"`
}

type components struct {
	Schemas         map[string]schema         `json:"schemas"`
	SecuritySchemes map[string]securityScheme `json:"securitySchemes"`
}

type securityScheme struct {
	Type        string `json:"type"`
	Scheme      string `json:"scheme,omitempty"`
	In          string `json:"in,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description"`
}

type schema struct {
	Ref                  string            `json:"$ref,omitempty"`
	OneOf                []schema          `json:"oneOf,omitempty"`
	Type                 any               `json:"type,omitempty"`
	Items                *schema           `json:"items,omitempty"`
	Properties           map[string]schema `json:"properties,omitempty"`
	Required             []string          `json:"required,omitempty"`
	AdditionalProperties *schema           `json:"additionalProperties,omitempty"`
	MinLength            *int              `json:"minLength,omitempty"`
	MaxLength            *int              `json:"maxLength,omitempty"`
	Examples             []any             `json:"examples,omitempty"`
}

// security states a route's scope (04-api.md, "Authentication and scopes"); a session has every scope.
func security(r web.Route) ([]map[string][]string, error) {
	switch r.Scope {
	case web.ScopePublic:
		return []map[string][]string{}, nil
	case web.ScopeRead, web.ScopeWrite, web.ScopeAdmin:
		return []map[string][]string{{"session": {}}, {"bearer": {string(r.Scope)}}}, nil
	case web.ScopeSession:
		return []map[string][]string{{"session": {}}}, nil
	default:
		return nil, fmt.Errorf("%s %s: scope %q has no OpenAPI security requirement", r.Method, r.Path, r.Scope)
	}
}

func openAPI(routes []web.Route, shapes []shape) ([]byte, error) {
	doc := document{
		Generated: header,
		OpenAPI:   "3.1.1",
		Info:      info{Title: "WTrain API", Version: "1"},
		// Relative to {base}api/v1/openapi.json, so it resolves to the installation's base path.
		Servers: []server{{URL: "../..", Description: "the installation's base path"}},
		Paths:   map[string]map[string]operation{},
		Components: components{
			Schemas: map[string]schema{},
			SecuritySchemes: map[string]securityScheme{
				"session": {Type: "apiKey", In: "cookie", Name: "wtrain_session", Description: "Browser session; it has every scope."},
				"bearer":  {Type: "http", Scheme: "bearer", Description: "API token wtr_…; it has the scopes it was created with."},
			},
		},
	}
	for _, r := range routes {
		sec, err := security(r)
		if err != nil {
			return nil, err
		}
		status := cmp.Or(r.Status, http.StatusOK)
		success := response{Description: http.StatusText(status)}
		if r.Response != nil {
			success.Content = jsonContent(r.Response)
		}
		op := operation{Summary: r.Summary, Security: sec, Responses: map[string]response{
			strconv.Itoa(status): success,
			"default":            {Description: "Error envelope", Content: jsonContent(apitypes.ErrorEnvelope{})},
		}}
		// A PUT under a client id creates with 201 and answers a repeat or a replace with 200 (ADR-0008).
		if r.Method == http.MethodPut && status == http.StatusCreated {
			op.Responses[strconv.Itoa(http.StatusOK)] = response{Description: http.StatusText(http.StatusOK), Content: success.Content}
		}
		for _, part := range strings.Split(r.Path, "/") {
			if name, ok := strings.CutPrefix(part, "{"); ok {
				op.Parameters = append(op.Parameters, parameter{
					Name: strings.TrimSuffix(name, "}"), In: "path", Required: true, Schema: schema{Type: "string"},
				})
			}
		}
		if r.Request != nil {
			op.RequestBody = &body{Required: true, Content: jsonContent(r.Request)}
		}
		if doc.Paths[r.Path] == nil {
			doc.Paths[r.Path] = map[string]operation{}
		}
		doc.Paths[r.Path][strings.ToLower(r.Method)] = op
	}
	for _, s := range shapes {
		obj := schema{Type: "object", Properties: map[string]schema{}}
		for _, f := range s.fields {
			p := jsonSchema(f.expr)
			p.MinLength, p.MaxLength = f.minLength, f.maxLength
			if f.example != nil {
				p.Examples = []any{f.example}
			}
			obj.Properties[f.name] = p
			if !f.optional {
				obj.Required = append(obj.Required, f.name)
			}
		}
		doc.Components.Schemas[s.name] = obj
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func jsonContent(v any) map[string]mediaType {
	return map[string]mediaType{"application/json": {Schema: schema{Ref: "#/components/schemas/" + reflect.TypeOf(v).Name()}}}
}

func jsonSchema(e expr) schema {
	var s schema
	switch e.kind {
	case kString:
		s.Type = "string"
	case kInteger:
		s.Type = "integer"
	case kNumber:
		s.Type = "number"
	case kBoolean:
		s.Type = "boolean"
	case kArray:
		items := jsonSchema(*e.elem)
		s.Type, s.Items = "array", &items
	case kRecord:
		values := jsonSchema(*e.elem)
		s.Type, s.AdditionalProperties = "object", &values
	case kRef:
		s.Ref = "#/components/schemas/" + e.ref
	}
	if !e.nullable {
		return s
	}
	if e.kind == kRef {
		return schema{OneOf: []schema{s, {Type: "null"}}}
	}
	s.Type = []string{s.Type.(string), "null"}
	return s
}

func typeScript(shapes []shape) []byte {
	var b strings.Builder
	b.WriteString("// " + header + "\n")
	for _, s := range shapes {
		if len(s.fields) == 0 {
			fmt.Fprintf(&b, "\nexport interface %s {}\n", s.name)
			continue
		}
		fmt.Fprintf(&b, "\nexport interface %s {\n", s.name)
		for _, f := range s.fields {
			name := f.name
			if f.optional {
				name += "?"
			}
			fmt.Fprintf(&b, "  %s: %s;\n", name, tsType(f.expr))
		}
		b.WriteString("}\n")
	}
	return []byte(b.String())
}

func tsType(e expr) string {
	var t string
	switch e.kind {
	case kString:
		t = "string"
	case kInteger, kNumber:
		t = "number"
	case kBoolean:
		t = "boolean"
	case kArray:
		t = tsType(*e.elem) + "[]"
		if e.elem.nullable {
			t = "(" + tsType(*e.elem) + ")[]"
		}
	case kRecord:
		t = "Record<string, " + tsType(*e.elem) + ">"
	case kRef:
		t = e.ref
	}
	if e.nullable {
		t += " | null"
	}
	return t
}

func zod(shapes []shape) []byte {
	var b strings.Builder
	b.WriteString("// " + header + "\n\nimport { z } from \"zod\";\n")
	for _, s := range shapes {
		if len(s.fields) == 0 {
			fmt.Fprintf(&b, "\nexport const %sSchema = z.object({});\n", s.name)
			continue
		}
		fmt.Fprintf(&b, "\nexport const %sSchema = z.object({\n", s.name)
		for _, f := range s.fields {
			fmt.Fprintf(&b, "  %s: %s,\n", f.name, zodField(f))
		}
		b.WriteString("});\n")
	}
	return []byte(b.String())
}

// zodField puts the length rules on the string itself, before .nullable(), where Zod has them.
func zodField(f field) string {
	base := f.expr
	base.nullable = false
	t := zodType(base)
	if f.minLength != nil {
		t += fmt.Sprintf(".min(%d)", *f.minLength)
	}
	if f.maxLength != nil {
		t += fmt.Sprintf(".max(%d)", *f.maxLength)
	}
	if f.expr.nullable {
		t += ".nullable()"
	}
	if f.optional {
		t += ".optional()"
	}
	return t
}

func zodType(e expr) string {
	var t string
	switch e.kind {
	case kString:
		t = "z.string()"
	case kInteger:
		t = "z.int()"
	case kNumber:
		t = "z.number()"
	case kBoolean:
		t = "z.boolean()"
	case kArray:
		t = "z.array(" + zodType(*e.elem) + ")"
	case kRecord:
		t = "z.record(z.string(), " + zodType(*e.elem) + ")"
	case kRef:
		t = e.ref + "Schema"
	}
	if e.nullable {
		t += ".nullable()"
	}
	return t
}
