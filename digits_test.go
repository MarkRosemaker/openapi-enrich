package enrich_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
	enrich "github.com/MarkRosemaker/openapi-enrich"
)

// enrichOne loads spec, enriches it with one GET of /a?query carrying header, and returns the operation.
func enrichOne(t *testing.T, spec, query string, header http.Header) *openapi.Operation {
	t.Helper()

	doc, err := openapi.LoadFromDataJSON([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}

	if header == nil {
		header = http.Header{}
	}

	if err := enrich.Enrich(doc, cassette.Interactions{{
		Request: cassette.Request{
			Method: http.MethodGet, Headers: header,
			URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a", RawQuery: query},
		},
		Response: cassette.Response{StatusCode: http.StatusOK, Headers: http.Header{}},
	}}); err != nil {
		t.Fatal(err)
	}

	return doc.Paths["/a"].Get
}

func param(t *testing.T, op *openapi.Operation, name string) *openapi.Parameter {
	t.Helper()

	for _, p := range op.Parameters {
		if p.Value.Name == name {
			return p.Value
		}
	}

	t.Fatalf("no parameter %q", name)

	return nil
}

func schemaOf(p *openapi.Parameter) *openapi.Schema {
	if p.Schema.Ref != nil {
		return p.Schema.Ref.Value
	}

	return p.Schema
}

// TestEnrich_DigitsDeclaredString: a parameter the specification declares a string takes a value of digits, sent
// with a plus or a leading zero or neither, and keeps the value as its example.
func TestEnrich_DigitsDeclaredString(t *testing.T) {
	t.Parallel()

	const (
		start  = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"servers":[{"url":"https://api.example.com"}],"paths":{"/a":{"get":{`
		result = `"responses":{"200":{"description":"OK"}}}}}`
	)

	declared := func(name, in string) string {
		return `{"name":"` + name + `","in":"` + in + `","required":true,"schema":{"type":"string","maxLength":60}}`
	}

	for _, value := range []string{"+966551234567", "01001234567", "966551234567"} {
		for name, spec := range map[string]string{
			"operation": start + `"parameters":[` + declared("number", "query") + `],` + result + `}`,
			"component": start + result + `,"components":{"parameters":{"Number":` + declared("number", "query") + `}}}`,
		} {
			t.Run(value+"/"+name, func(t *testing.T) {
				t.Parallel()

				s := schemaOf(param(t, enrichOne(t, spec, url.Values{"number": {value}}.Encode(), nil), "number"))
				if s.Type != openapi.TypeString || s.MaxLength == nil || *s.MaxLength != 60 {
					t.Fatalf("got %s (maxLength %v), want the declared string", s.Type, s.MaxLength)
				}

				if got := string(s.Example); got != `"`+value+`"` {
					t.Fatalf("example %s, want %q", got, value)
				}
			})
		}
	}

	t.Run("header", func(t *testing.T) {
		t.Parallel()

		spec := start + `"parameters":[` + declared("X-Phone", "header") + `],` + result + `}`

		s := schemaOf(param(t, enrichOne(t, spec, "", http.Header{"X-Phone": {"01001234567"}}), "X-Phone"))
		if s.Type != openapi.TypeString {
			t.Fatalf("got %s, want the declared string", s.Type)
		}
	})

	t.Run("comma list", func(t *testing.T) {
		t.Parallel()

		spec := start + `"parameters":[{"name":"ids","in":"query","explode":false,"schema":{"type":"array","items":{"type":"string"}}}],` + result + `}`

		s := schemaOf(param(t, enrichOne(t, spec, "ids=12,34", nil), "ids"))
		if s.Type != openapi.TypeArray || s.Items.Type != openapi.TypeString {
			t.Fatalf("got %s of %s, want the declared array of strings", s.Type, s.Items.Type)
		}
	})
}

// TestEnrich_DigitsInferred: with nothing declared, digits are an integer only when written the way an integer
// is written back. A plus or a leading zero is part of the value, which an integer would lose.
func TestEnrich_DigitsInferred(t *testing.T) {
	t.Parallel()

	const spec = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"servers":[{"url":"https://api.example.com"}],"paths":{"/a":{"get":{"responses":{"200":{"description":"OK"}}}}}}`

	for value, want := range map[string]openapi.DataType{
		"42":            openapi.TypeInteger,
		"0":             openapi.TypeInteger,
		"-5":            openapi.TypeInteger,
		"01001234567":   openapi.TypeString,
		"+966551234567": openapi.TypeString,
		"-0":            openapi.TypeString,
		"007":           openapi.TypeString,
	} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			s := schemaOf(param(t, enrichOne(t, spec, url.Values{"n": {value}}.Encode(), nil), "n"))
			if s.Type != want {
				t.Fatalf("got %s, want %s", s.Type, want)
			}
		})
	}
}
