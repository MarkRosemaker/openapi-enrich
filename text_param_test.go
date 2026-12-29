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

	doc, err := enrichGet(t, spec, query, header)
	if err != nil {
		t.Fatal(err)
	}

	return doc.Paths["/a"].Get
}

func enrichGet(t *testing.T, spec, query string, header http.Header) (*openapi.Document, error) {
	t.Helper()

	doc, err := openapi.LoadFromDataJSON([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}

	if header == nil {
		header = http.Header{}
	}

	return doc, enrich.Enrich(doc, cassette.Interactions{{
		Request: cassette.Request{
			Method: http.MethodGet, Headers: header,
			URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a", RawQuery: query},
		},
		Response: cassette.Response{StatusCode: http.StatusOK, Headers: http.Header{}},
	}})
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

// TestEnrich_TextDeclaredString: a value sent as text never contradicts a declared string, so a parameter the
// specification declares a string takes digits, sent with a plus or a leading zero or neither, true and a comma
// list, and keeps the value as its example.
func TestEnrich_TextDeclaredString(t *testing.T) {
	t.Parallel()

	const (
		start  = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"servers":[{"url":"https://api.example.com"}],"paths":{"/a":{"get":{`
		result = `"responses":{"200":{"description":"OK"}}}}}`
	)

	declared := func(name, in string) string {
		return `{"name":"` + name + `","in":"` + in + `","required":true,"schema":{"type":"string","maxLength":60}}`
	}

	for _, value := range []string{"+966551234567", "01001234567", "966551234567", "true", "a,b"} {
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

				if p := param(t, enrichOne(t, spec, url.Values{"number": {value}}.Encode(), nil), "number"); p.Explode != nil {
					t.Fatalf("explode %v, want it unset", *p.Explode)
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

// TestEnrich_Decimals: a decimal in a query is a number where one is declared, however it is written, and where nothing
// is, if it is written the way a number is written back. A declared string stays one.
func TestEnrich_Decimals(t *testing.T) {
	t.Parallel()

	const (
		number = `{"type":"number","format":"float","minimum":-90}`
		list   = `{"type":"array","items":{"type":"number"}}`
		codes  = `{"type":"array","items":{"type":"string"}}`
	)

	for _, tc := range []struct {
		declared, query string // the schema of the parameter p, if any, and the query of the call
		want            openapi.DataType
		items           openapi.DataType
		format          openapi.Format // of the number, or of the items
	}{
		{"", "p=48.87063", openapi.TypeNumber, "", openapi.FormatDouble},
		{"", "p=-0.5", openapi.TypeNumber, "", openapi.FormatDouble},
		{"", "p=1.10", openapi.TypeString, "", ""},
		{"", "p=1.5.1", openapi.TypeString, "", ""},
		{"", "p=52.52,13", openapi.TypeArray, openapi.TypeNumber, openapi.FormatDouble},
		{number, "p=48.870", openapi.TypeNumber, "", openapi.FormatFloat},
		{number, "p=48.87", openapi.TypeNumber, "", openapi.FormatFloat},
		{number, "p=48", openapi.TypeNumber, "", openapi.FormatFloat},
		{`{"type":"integer"}`, "p=48.50", openapi.TypeNumber, "", ""},
		{`{"type":"string"}`, "p=48.87", openapi.TypeString, "", ""},
		{list, "p=52.520,13", openapi.TypeArray, openapi.TypeNumber, openapi.FormatDouble},
		{list, "p=52.5&p=13.40", openapi.TypeArray, openapi.TypeNumber, openapi.FormatDouble},
		{list, "p=52.50", openapi.TypeArray, openapi.TypeNumber, openapi.FormatDouble},
		{codes, "p=69002", openapi.TypeArray, openapi.TypeString, ""},
		{codes, "p=1.5,2", openapi.TypeArray, openapi.TypeString, ""},
	} {
		t.Run(tc.declared+tc.query, func(t *testing.T) {
			t.Parallel()

			var params string
			if tc.declared != "" {
				params = `"parameters":[{"name":"p","in":"query","schema":` + tc.declared + `}],`
			}

			s := schemaOf(param(t, enrichOne(t, `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"servers":[{"url":"https://api.example.com"}],"paths":{"/a":{"get":{`+
				params+`"responses":{"200":{"description":"OK"}}}}}}`, tc.query, nil), "p"))
			if s.Type != tc.want {
				t.Fatalf("got %q, want %q", s.Type, tc.want)
			}

			if tc.items != "" {
				if s = s.Items; s.Type != tc.items {
					t.Fatalf("got items %q, want %q", s.Type, tc.items)
				}
			}

			if s.Type == openapi.TypeNumber && s.Format != tc.format {
				t.Errorf("got format %q, want %q", s.Format, tc.format)
			}
		})
	}
}
