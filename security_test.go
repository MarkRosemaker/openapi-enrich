package enrich

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
)

func TestHoistSecurity_AllOpsHaveSameReq(t *testing.T) {
	// When every operation has the same security requirement it should be
	// hoisted to document level and removed from the operations.
	doc := docWithOps(
		opWithSecurity(openapi.SecurityRequirement{schemeNameBearer: {}}),
		opWithSecurity(openapi.SecurityRequirement{schemeNameBearer: {}}),
	)

	hoistSecurity(doc)

	// expect bearerAuth hoisted to doc level
	if got, want := len(doc.Security), 1; got != want {
		t.Errorf("len(doc.Security)=%d, want=%d", got, want)
	} else if got, want := doc.Security[0], (openapi.SecurityRequirement{schemeNameBearer: {}}); !got.Equals(want) {
		t.Errorf("doc.Security[0]=%v, want=%v", got, want)
	}

	for _, pi := range doc.Paths {
		for _, op := range pi.Operations {
			if op.Security != nil {
				t.Error("expected op-level security to be cleared after hoisting")
			}
		}
	}
}

func TestHoistSecurity_NotAllOpsHaveReq(t *testing.T) {
	// If not every operation carries a requirement it must NOT be hoisted.
	doc := docWithOps(
		opWithSecurity(openapi.SecurityRequirement{schemeNameBearer: {}}),
		opWithSecurity(), // no security
	)

	hoistSecurity(doc)

	if doc.Security != nil {
		t.Errorf("expected no hoisting when not all ops have the requirement, got %v", doc.Security)
	}
}

func TestHoistSecurity_PartOfAList(t *testing.T) {
	// The first op accepts either scheme. Hoisting bearerAuth alone would leave it requiring apiKey.
	bearer := openapi.SecurityRequirement{schemeNameBearer: {}}
	apiKey := openapi.SecurityRequirement{"apiKey": {}}

	doc := docWithOps(
		opWithSecurity(bearer, apiKey),
		opWithSecurity(bearer),
	)

	hoistSecurity(doc)

	if doc.Security != nil {
		t.Fatalf("expected no hoisting, got %v", doc.Security)
	}

	if ops := allOperations(doc); !sameRequirements(ops[0].Security, openapi.SecurityRequirements{bearer, apiKey}) &&
		!sameRequirements(ops[1].Security, openapi.SecurityRequirements{bearer, apiKey}) {
		t.Errorf("an op should still accept either scheme, got %v and %v", ops[0].Security, ops[1].Security)
	}
}

func TestHoistSecurity_NoOps(t *testing.T) {
	doc := NewDocument()
	hoistSecurity(doc) // must not panic

	if doc.Security != nil {
		t.Error("expected no security on empty doc")
	}
}

func TestHoistSecurity_NoneNeeded(t *testing.T) {
	// The document defines a scheme, so it must say that no operation needs it: codegen would send it otherwise.
	doc := docWithOps(opWithSecurity(), opWithSecurity())
	doc.Components.SecuritySchemes = openapi.SecuritySchemes{}
	doc.Components.SecuritySchemes.Set(schemeNameBearer, &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
		Type: openapi.SecuritySchemeTypeHTTP, Scheme: openapi.SecuritySchemeBearer,
	}})

	hoistSecurity(doc)

	if doc.Security == nil || len(doc.Security) != 0 {
		t.Errorf("document security is %#v, want none stated", doc.Security)
	}

	for _, op := range allOperations(doc) {
		if op.Security != nil {
			t.Errorf("op security is %#v, want it hoisted", op.Security)
		}
	}
}

func TestHoistSecurity_NoSecurity(t *testing.T) {
	doc := docWithOps(
		opWithSecurity(), // explicit empty
		opWithSecurity(),
	)
	hoistSecurity(doc)

	if doc.Security != nil {
		t.Error("expected no hoisting when ops have no security")
	}
}

func TestEnrich_Unauthenticated(t *testing.T) {
	bearer := openapi.SecurityRequirement{schemeNameBearer: {}}

	call := func(path string, auth bool) *cassette.Interaction {
		h := http.Header{}
		if auth {
			h.Set("Authorization", "Bearer tok1")
		}

		return &cassette.Interaction{
			Request: cassette.Request{Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: path}, Headers: h},
			Response: cassette.Response{
				StatusCode: http.StatusOK,
				Headers:    http.Header{"Content-Type": {"application/json"}},
				Body:       []byte(`[]`),
			},
		}
	}

	for _, tc := range []struct {
		name  string
		calls cassette.Interactions
		doc   openapi.SecurityRequirements
		ops   map[string]openapi.SecurityRequirements
	}{
		{
			name:  "one operation without credentials",
			calls: cassette.Interactions{call("/users", true), call("/health", false)},
			ops: map[string]openapi.SecurityRequirements{
				"/users":  {bearer},
				"/health": {},
			},
		},
		{
			name:  "optional credentials, either order",
			calls: cassette.Interactions{call("/users", true), call("/users", false), call("/posts", false), call("/posts", true)},
			doc:   openapi.SecurityRequirements{anonymous, bearer},
			ops:   map[string]openapi.SecurityRequirements{"/users": nil, "/posts": nil},
		},
		{
			name:  "no operation needs credentials",
			calls: cassette.Interactions{call("/users", false), call("/posts", false)},
			ops:   map[string]openapi.SecurityRequirements{"/users": nil, "/posts": nil},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := NewDocument()
			if err := Enrich(doc, tc.calls); err != nil {
				t.Fatal(err)
			}

			if !sameRequirements(doc.Security, tc.doc) || (doc.Security == nil) != (tc.doc == nil) {
				t.Errorf("document security is %v, want %v", doc.Security, tc.doc)
			}

			for path, want := range tc.ops {
				got := doc.Paths[openapi.Path(path)].Get.Security
				if !sameRequirements(got, want) || (got == nil) != (want == nil) {
					t.Errorf("%s security is %#v, want %#v", path, got, want)
				}
			}
		})
	}
}

func TestEnrich_UnauthenticatedAfterHoisting(t *testing.T) {
	// A document enriched before holds bearerAuth at its level; a new call without credentials overrides it.
	bearer := openapi.SecurityRequirement{schemeNameBearer: {}}
	doc := docWithOps(&openapi.Operation{})
	doc.Security = openapi.SecurityRequirements{bearer}
	doc.Components.SecuritySchemes = openapi.SecuritySchemes{}
	doc.Components.SecuritySchemes.Set(schemeNameBearer, &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
		Type: openapi.SecuritySchemeTypeHTTP, Scheme: openapi.SecuritySchemeBearer,
	}})

	if err := Enrich(doc, cassette.Interactions{{
		Request:  cassette.Request{Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/health"}, Headers: http.Header{}},
		Response: cassette.Response{StatusCode: http.StatusNoContent},
	}}); err != nil {
		t.Fatal(err)
	}

	if got := doc.Paths["/health"].Get.Security; got == nil || len(got) != 0 {
		t.Errorf("security is %#v, want none", got)
	}

	if !doc.Security.Contains(bearer) {
		t.Errorf("document security is %v, want bearerAuth kept", doc.Security)
	}

	// the other operation held bearerAuth from before, so a call without credentials makes them optional
	if err := Enrich(doc, cassette.Interactions{{
		Request:  cassette.Request{Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a"}, Headers: http.Header{}},
		Response: cassette.Response{StatusCode: http.StatusNoContent},
	}}); err != nil {
		t.Fatal(err)
	}

	if got, want := doc.Paths["/a"].Get.Security, (openapi.SecurityRequirements{anonymous, bearer}); !sameRequirements(got, want) {
		t.Errorf("security is %v, want %v", got, want)
	}
}

// helpers

func docWithOps(ops ...*openapi.Operation) *openapi.Document {
	doc := NewDocument()
	doc.Paths = openapi.Paths{}
	for i, op := range ops {
		pi := &openapi.PathItem{}
		pi.SetOperation(http.MethodGet, op)
		doc.Paths.Set(openapi.Path("/"+string(rune('a'+i))), pi)
	}

	return doc
}

func opWithSecurity(reqs ...openapi.SecurityRequirement) *openapi.Operation {
	op := &openapi.Operation{}
	op.Security = openapi.SecurityRequirements(reqs)
	return op
}

func allOperations(doc *openapi.Document) []*openapi.Operation {
	var ops []*openapi.Operation
	for _, pi := range doc.Paths {
		for _, op := range pi.Operations {
			ops = append(ops, op)
		}
	}

	return ops
}

func TestEnrich_ReusesDeclaredScheme(t *testing.T) {
	// The spec declares its bearer scheme under a name of its own; a recorded bearer token is that scheme.
	declared := openapi.SecurityRequirement{"HTTPBearer": {}}
	doc := docWithOps(&openapi.Operation{})
	doc.Components.SecuritySchemes = openapi.SecuritySchemes{}
	doc.Components.SecuritySchemes.Set("HTTPBearer", &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
		Type: openapi.SecuritySchemeTypeHTTP, Scheme: "Bearer",
	}})

	if err := Enrich(doc, cassette.Interactions{{
		Request: cassette.Request{
			Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a"},
			Headers: http.Header{"Authorization": {"Bearer ***"}},
		},
		Response: cassette.Response{StatusCode: http.StatusNoContent},
	}}); err != nil {
		t.Fatal(err)
	}

	if _, ok := doc.Components.SecuritySchemes[schemeNameBearer]; ok {
		t.Errorf("added %s beside HTTPBearer", schemeNameBearer)
	}

	if got := effectiveSecurity(doc, doc.Paths["/a"].Get, false); !sameRequirements(got, openapi.SecurityRequirements{declared}) {
		t.Errorf("security is %v, want %v", got, declared)
	}
}

func TestEnrich_DeclaredAPIKey(t *testing.T) {
	// A key sent where the spec's apiKey scheme says is that credential, not a parameter of the operation, and the
	// operation requires it.
	for _, tc := range []struct {
		in      openapi.SecuritySchemeIn
		request func(*cassette.Request)
	}{
		{openapi.SecuritySchemeInHeader, func(r *cassette.Request) { r.Headers.Set("X-Finnhub-Token", "****") }},
		{openapi.SecuritySchemeInQuery, func(r *cassette.Request) { r.URL.RawQuery = "symbol=AA&token=****" }},
		{openapi.SecuritySchemeInCookie, func(r *cassette.Request) { r.Headers.Set("Cookie", "session=****") }},
	} {
		t.Run(string(tc.in), func(t *testing.T) {
			name := map[openapi.SecuritySchemeIn]string{
				openapi.SecuritySchemeInHeader: "X-Finnhub-Token",
				openapi.SecuritySchemeInQuery:  "token",
				openapi.SecuritySchemeInCookie: "session",
			}[tc.in]

			apiKey := openapi.SecurityRequirement{"api_key": {}}
			doc := docWithOps(&openapi.Operation{})
			doc.Security = openapi.SecurityRequirements{apiKey}
			doc.Components.SecuritySchemes = openapi.SecuritySchemes{}
			doc.Components.SecuritySchemes.Set("api_key", &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
				Type: openapi.SecuritySchemeTypeAPIKey, In: tc.in, Name: name,
			}})

			req := cassette.Request{
				Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a"},
				Headers: http.Header{},
			}
			tc.request(&req)

			if err := Enrich(doc, cassette.Interactions{{Request: req, Response: cassette.Response{StatusCode: http.StatusNoContent}}}); err != nil {
				t.Fatal(err)
			}

			op := doc.Paths["/a"].Get
			if got := effectiveSecurity(doc, op, false); !sameRequirements(got, openapi.SecurityRequirements{apiKey}) {
				t.Errorf("security is %v, want %v", got, apiKey)
			}

			for _, p := range op.Parameters {
				if p.Value != nil && p.Value.Name == name {
					t.Errorf("the key became a parameter: %+v", p.Value)
				}
			}

			if _, ok := doc.Components.Parameters[name]; ok {
				t.Errorf("the key became a component parameter")
			}
		})
	}
}

func TestEnrich_DeclaredAPIKeysTogether(t *testing.T) {
	// A request that carries two keys meets the one requirement that lists both, and adds no requirement of either
	// alone.
	both := openapi.SecurityRequirement{"api_key": {}, "secret": {}}
	doc := docWithOps(&openapi.Operation{})
	doc.Security = openapi.SecurityRequirements{both}
	doc.Components.SecuritySchemes = openapi.SecuritySchemes{}

	for name, header := range map[openapi.SecuritySchemeName]string{"api_key": "X-Api-Key", "secret": "X-Api-Secret"} {
		doc.Components.SecuritySchemes.Set(name, &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
			Type: openapi.SecuritySchemeTypeAPIKey, In: openapi.SecuritySchemeInHeader, Name: header,
		}})
	}

	req := cassette.Request{
		Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a"},
		Headers: http.Header{"X-Api-Key": {"****"}, "X-Api-Secret": {"****"}},
	}

	if err := Enrich(doc, cassette.Interactions{{Request: req, Response: cassette.Response{StatusCode: http.StatusNoContent}}}); err != nil {
		t.Fatal(err)
	}

	if got := effectiveSecurity(doc, doc.Paths["/a"].Get, false); !sameRequirements(got, openapi.SecurityRequirements{both}) {
		t.Errorf("security is %v, want %v", got, both)
	}
}

func TestEnrich_KeyAndTokenTogether(t *testing.T) {
	// A request that carries a key and a bearer token says they go together: it meets a requirement that lists both,
	// or one of the two alone, and where nothing is known yet, both are what the operation requires.
	key := openapi.SecurityRequirement{"key": {}}
	token := openapi.SecurityRequirement{"token": {}}
	both := openapi.SecurityRequirement{"key": {}, "token": {}}

	for name, tc := range map[string]struct{ declared, want openapi.SecurityRequirements }{
		"both":         {openapi.SecurityRequirements{both}, openapi.SecurityRequirements{both}},
		"either":       {openapi.SecurityRequirements{key, token}, openapi.SecurityRequirements{key, token}},
		"key alone":    {openapi.SecurityRequirements{key}, openapi.SecurityRequirements{key}},
		"optional":     {openapi.SecurityRequirements{anonymous}, openapi.SecurityRequirements{anonymous, both}},
		"none so far":  {openapi.SecurityRequirements{}, openapi.SecurityRequirements{anonymous, both}},
		"not declared": {nil, openapi.SecurityRequirements{both}},
	} {
		t.Run(name, func(t *testing.T) {
			doc := docWithOps(&openapi.Operation{Security: tc.declared})
			doc.Components.SecuritySchemes = openapi.SecuritySchemes{}
			doc.Components.SecuritySchemes.Set("key", &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
				Type: openapi.SecuritySchemeTypeAPIKey, In: openapi.SecuritySchemeInHeader, Name: "simkl-api-key",
			}})
			doc.Components.SecuritySchemes.Set("token", &openapi.SecuritySchemeRef{Value: &openapi.SecurityScheme{
				Type: openapi.SecuritySchemeTypeHTTP, Scheme: openapi.SecuritySchemeBearer,
			}})

			if err := Enrich(doc, cassette.Interactions{{
				Request: cassette.Request{
					Method: http.MethodGet, URL: url.URL{Scheme: "https", Host: "api.example.com", Path: "/a"},
					Headers: http.Header{"Authorization": {"Bearer ***"}, "Simkl-Api-Key": {"***"}},
				},
				Response: cassette.Response{StatusCode: http.StatusNoContent},
			}}); err != nil {
				t.Fatal(err)
			}

			if got := effectiveSecurity(doc, doc.Paths["/a"].Get, false); !sameRequirements(got, tc.want) {
				t.Errorf("security is %v, want %v", got, tc.want)
			}
		})
	}
}
