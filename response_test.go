package enrich

import (
	"net/http"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
)

func TestBuildResponse_JSON(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"application/json"}},
		Body:       []byte(`{"id":1,"name":"Alice"}`),
	}

	r, _, err := buildResponse(resp, nil)
	if err != nil {
		t.Fatal(err)
	}

	if r.Description != "OK" {
		t.Errorf("description: got %q, want OK", r.Description)
	}

	if len(r.Content) == 0 {
		t.Fatal("expected content")
	}

	mt := r.Content["application/json"]
	if mt == nil {
		t.Fatal("expected application/json content")
	}

	if mt.Schema == nil {
		t.Fatal("expected schema")
	}

	if mt.Schema.Type != openapi.TypeObject {
		t.Errorf("schema type: got %q, want object", mt.Schema.Type)
	}
}

// TestBuildResponse_DeclaredTuple covers a body whose null alone does not tell it is a tuple, as the World Bank's page
// without results: read by position where the document declares a tuple of its length, and else as the list it seems.
func TestBuildResponse_DeclaredTuple(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"application/json"}},
		Body:       []byte(`[{"total":0},null]`),
	}

	declaring := func(positions ...*openapi.Schema) *openapi.Response {
		return &openapi.Response{Content: openapi.Content{
			"application/json": {Schema: &openapi.Schema{Type: openapi.TypeArray, PrefixItems: positions}},
		}}
	}

	object, array := &openapi.Schema{Type: openapi.TypeObject}, &openapi.Schema{Type: openapi.TypeArray}

	for name, tc := range map[string]struct {
		existing *openapi.Response
		tuple    bool
	}{
		"declared":         {existing: declaring(object, array), tuple: true},
		"of other length":  {existing: declaring(object, array, array)},
		"a list":           {existing: declaring()},
		"not declared yet": {},
	} {
		t.Run(name, func(t *testing.T) {
			r, _, err := buildResponse(resp, tc.existing)
			if err != nil {
				t.Fatal(err)
			}

			s := r.Content["application/json"].Schema
			if !tc.tuple {
				if s.Items == nil || len(s.PrefixItems) != 0 {
					t.Errorf("got %d prefixItems, want a list", len(s.PrefixItems))
				}

				return
			}

			if s.Items != nil || len(s.PrefixItems) != 2 || s.PrefixItems[0].Type != openapi.TypeObject || s.PrefixItems[1].Type != openapi.TypeNull {
				t.Errorf("got items %v and prefixItems %v, want a tuple of an object and null", s.Items, s.PrefixItems)
			}
		})
	}
}

func TestBuildResponse_NoBody(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: 204,
		Headers:    http.Header{},
		Body:       nil,
	}

	r, _, err := buildResponse(resp, nil)
	if err != nil {
		t.Fatal(err)
	}

	if r.Description != "No Content" {
		t.Errorf("description: got %q, want No Content", r.Description)
	}

	if len(r.Content) != 0 {
		t.Errorf("expected no content for 204 with no body, got %d entries", len(r.Content))
	}
}

func TestBuildResponse_TextPlain(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"text/plain"}},
		Body:       []byte("Hello, World!"),
	}

	r, _, err := buildResponse(resp, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(r.Content) == 0 {
		t.Fatal("expected content for text/plain")
	}

	mt := r.Content["text/plain"]
	if mt == nil || mt.Schema == nil {
		t.Fatal("expected text/plain schema")
	}

	if mt.Schema.Type != openapi.TypeString {
		t.Errorf("schema type: got %q, want string", mt.Schema.Type)
	}
}

func TestBuildResponse_TextPlain_SameAsStatus(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"text/plain"}},
		Body:       []byte("OK"),
	}

	r, _, err := buildResponse(resp, nil)
	if err != nil {
		t.Fatal(err)
	}
	// When body == status text, no schema
	if len(r.Content) != 0 {
		t.Errorf("expected no content when body matches status text, got %d", len(r.Content))
	}
}

func TestBuildResponse_HTML(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"text/html"}},
		Body:       []byte(`<html><body>hello</body></html>`),
	}

	r, _, err := buildResponse(resp, nil)
	if err != nil {
		t.Fatal(err)
	}

	mt := r.Content["text/html"]
	if mt == nil {
		t.Fatal("expected text/html entry")
	}
	// HTML: no schema, just a placeholder entry
	if mt.Schema != nil {
		t.Error("expected no schema for HTML response")
	}
}

func TestBuildResponse_UnknownStatus(t *testing.T) {
	resp := &cassette.Response{
		StatusCode: 599,
		Headers:    http.Header{},
	}

	r, _, err := buildResponse(resp, nil)
	if err != nil {
		t.Fatal(err)
	}

	if r.Description == "" {
		t.Error("expected non-empty description for unknown status code")
	}
}

func TestIsJSONMediaType(t *testing.T) {
	yes := []string{"application/json", "application/vnd.api+json", "application/hal+json"}
	for _, mt := range yes {
		if !isJSONMediaType(mt) {
			t.Errorf("expected %q to be JSON media type", mt)
		}
	}

	no := []string{"text/plain", "text/html", "application/xml", "multipart/form-data"}
	for _, mt := range no {
		if isJSONMediaType(mt) {
			t.Errorf("expected %q NOT to be JSON media type", mt)
		}
	}
}
