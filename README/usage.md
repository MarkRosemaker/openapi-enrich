### The command

```bash
go get -tool github.com/MarkRosemaker/openapi-enrich/cmd/openapi-enrich
mkdir api
```

List the calls to make in `api/interactions.json`:

```json
[
	{"request": {"method": "GET", "url": "https://api.example.com/users"}},
	{"request": {"method": "GET", "url": "https://api.example.com/users/1"}}
]
```

Then run it:

```bash
go tool openapi-enrich
```

It makes every call that has no response yet, writes the responses into the same file, and
writes what they show into `api/openapi.json`. To learn more of the API, add calls and run it
again: what is recorded is not called again. Without a file, it writes one with an empty call
to fill in.

| Flag | |
|---|---|
| `-spec` | the specification, if not `api/openapi.json` |
| `-ia` | the calls, if not `api/interactions.json` |
| `-auth` | the `Authorization` header to send, such as `"Bearer …"`, which is masked in the file |
| `-trim-examples` | the number of elements to keep of each list in a recorded response; it is learned from whole first, so a response can be added to the file as it came |

### The package

```bash
go get github.com/MarkRosemaker/openapi-enrich
```

```go
import (
    "github.com/MarkRosemaker/cassette"
    enrich "github.com/MarkRosemaker/openapi-enrich"
)

// Start from a minimal document or load an existing spec.
doc := enrich.NewDocument()

interactions := cassette.Interactions{
    {
        Request: cassette.Request{
            Method:  "GET",
            URL:     url.URL{Scheme: "https", Host: "api.example.com", Path: "/users"},
            Headers: http.Header{},
        },
        Response: cassette.Response{
            StatusCode: http.StatusOK,
            Headers:    http.Header{"Content-Type": {"application/json"}},
            Body:       []byte(`[{"id":1,"name":"Alice"}]`),
        },
    },
}

if err := enrich.Enrich(doc, interactions); err != nil {
    log.Fatal(err)
}
```

The main public function is:

```go
func Enrich(doc *openapi.Document, interactions cassette.Interactions) error
```

Schemas are left inline — the caller composes any post-processing as needed.
