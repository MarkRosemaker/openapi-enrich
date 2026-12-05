package enrich

import (
	"encoding/json/jsontext"
	"net/http"
	"strings"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
)

func TestParseHTMLSources_errors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ ext, err string }{
		{`[]`, "want an object"},
		{`{}`, "names no value"},
		{`{"a":{}}`, `["a"]: neither jsonLD nor nextFlight`},
		{`{"a":{"jsonLD":true,"nextFlight":{"member":"b"}}}`, `["a"]: both jsonLD and nextFlight`},
		{`{"a":{"nextFlight":{}}}`, `["a"]: nextFlight: neither member nor props`},
		{`{"a":{"nextFlight":{"member":"b","props":"C"}}}`, `["a"]: nextFlight: both member and props`},
		{`{"a":{"css":"b"}}`, `unknown object member name "css"`},
	} {
		if _, err := parseHTMLSources([]byte(tc.ext)); err == nil || !strings.Contains(err.Error(), tc.err) {
			t.Errorf("%s: got %v, want %q", tc.ext, err, tc.err)
		}
	}
}

// TestProcessResponse_htmlEnums grows an enum a value a page carries declares, from the value rather than the page.
func TestProcessResponse_htmlEnums(t *testing.T) {
	t.Parallel()

	kind := &openapi.Schema{Type: openapi.TypeString, Enum: []jsontext.Value{jsontext.Value(`"image"`)}}
	op := &openapi.Operation{Responses: openapi.OperationResponses{}} //nolint:exhaustive
	op.Responses.Set("200", &openapi.ResponseRef{Value: &openapi.Response{
		Description: "OK",
		Content: openapi.Content{"text/html": {
			Schema: &openapi.Schema{Type: openapi.TypeObject, Properties: openapi.Schemas{
				"snaps": {Type: openapi.TypeArray, Items: &openapi.Schema{
					Type:       openapi.TypeObject,
					Properties: openapi.Schemas{"kind": kind},
				}},
			}},
			Extensions: openapi.Extensions(`{"x-html":{"snaps":{"nextFlight":{"member":"snaps"}}}}`),
		}},
	}})

	if err := processResponse(op, &cassette.Response{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": {"text/html"}},
		Body:       []byte(`<script>self.__next_f.push([1,"1:{\"snaps\":[{\"kind\":\"image\"},{\"kind\":\"video\"}]}\n"])</script>`),
	}); err != nil {
		t.Fatal(err)
	}

	if len(kind.Enum) != 2 || string(kind.Enum[1]) != `"video"` {
		t.Fatalf("enum: %v", kind.Enum)
	}
}
