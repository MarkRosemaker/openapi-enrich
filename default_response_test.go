package enrich_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
	enrich "github.com/MarkRosemaker/openapi-enrich"
)

// errorSpec declares an operation whose errors are its default response, as Neon's are.
const errorSpec = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"servers":[{"url":"https://api.example.com"}],` +
	`"paths":{"/a":{"get":{"responses":{"200":{"description":"OK"},"default":{"description":"General Error",` +
	`"content":{"application/json":{"schema":{"type":"object","required":["code","message"],` +
	`"properties":{"code":{"type":"string"},"message":{"type":"string"},"request_id":{"type":"string"}}}}}}}}}}}`

// enrichStatus enriches spec with one GET of /a answered status with body, and returns the operation's responses.
func enrichStatus(t *testing.T, spec string, status int, body string) openapi.OperationResponses {
	t.Helper()

	doc, err := openapi.LoadFromDataJSON([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}

	if err := enrich.Enrich(doc, cassette.Interactions{{
		Request: cassette.Request{
			Method: http.MethodGet, Headers: http.Header{},
			URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a"},
		},
		Response: cassette.Response{
			StatusCode: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: cassette.Body(body),
		},
	}}); err != nil {
		t.Fatal(err)
	}

	return doc.Paths["/a"].Get.Responses
}

func TestEnrich_ErrorFitsDefault(t *testing.T) {
	t.Parallel()

	rs := enrichStatus(t, errorSpec, http.StatusNotFound, `{"request_id":"r","code":"NOT_FOUND","message":"not found"}`)
	if _, ok := rs["404"]; ok {
		t.Error("a 404 the default response describes was declared on its own")
	}

	if d := rs[openapi.StatusCodeDefault].Value.Description; d != "General Error" {
		t.Errorf("default response's description: got %q", d)
	}
}

func TestEnrich_ErrorOwnResponse(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, spec, body string
		status           int
	}{
		{"a member the default does not declare", errorSpec, `{"code":"X","message":"m","detail":"d"}`, http.StatusNotFound},
		{"a member the default requires missing", errorSpec, `{"code":"X"}`, http.StatusNotFound},
		{"no object", errorSpec, `["x"]`, http.StatusNotFound},
		{"a success", errorSpec, `{"code":"X","message":"m"}`, http.StatusCreated},
		{
			"no default",
			`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"servers":[{"url":"https://api.example.com"}],` +
				`"paths":{"/a":{"get":{"responses":{"200":{"description":"OK"}}}}}}`,
			`{"code":"X","message":"m"}`, http.StatusNotFound,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rs := enrichStatus(t, tc.spec, tc.status, tc.body)
			if _, ok := rs[openapi.StatusCode(strconv.Itoa(tc.status))]; !ok {
				t.Errorf("no response of its own for %d", tc.status)
			}
		})
	}
}
