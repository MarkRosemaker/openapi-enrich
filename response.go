package enrich

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"mime"
	"net/http"
	"strings"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
	"github.com/go-api-libs/api/jsonld"
)

// buildResponse constructs an openapi.Response from an observed HTTP response.
func buildResponse(resp *cassette.Response) (*openapi.Response, error) {
	description := http.StatusText(resp.StatusCode)
	if description == "" {
		description = "response"
	}

	r := &openapi.Response{Description: description}

	ct := resp.Headers.Get("Content-Type")
	if ct == "" || len(resp.Body) == 0 && !resp.BodyOmitted {
		return r, nil
	}

	mediaType, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return r, nil
	}

	switch {
	case !cassette.IsText(mediaType):
		// a zip, a PDF, an image or the like, which the recording does not keep
		r.Content = openapi.Content{}
		r.Content.Set(openapi.MediaRange(mediaType), &openapi.MediaType{Schema: binarySchema()})

	case isJSONMediaType(mediaType):
		schema, err := newSchemaFromJSON(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("creating schema from JSON: %w", err)
		}

		r.Content = openapi.Content{}
		r.Content.Set(openapi.MediaRange(mediaType), &openapi.MediaType{
			Schema: schema,
		})

	case isXMLMediaType(mediaType):
		schema, err := newSchemaFromXML(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("creating schema from XML: %w", err)
		}

		r.Content = openapi.Content{}
		r.Content.Set(openapi.MediaRange(mediaType), &openapi.MediaType{Schema: schema})

	case mediaType == "text/plain":
		bodyStr := strings.TrimSpace(string(resp.Body))
		if !strings.EqualFold(bodyStr, description) {
			r.Content = openapi.Content{}
			r.Content.Set(openapi.MediaRange(mediaType), &openapi.MediaType{
				Schema: &openapi.Schema{Type: openapi.TypeString},
			})
		}

	case mediaType == "text/html":
		mt, err := htmlMediaType(resp.Body)
		if err != nil {
			return nil, err
		}

		r.Content = openapi.Content{}
		r.Content.Set(openapi.MediaRange(mediaType), mt)
	}

	return r, nil
}

func isJSONMediaType(mediaType string) bool {
	return mediaType == "application/json" ||
		strings.HasSuffix(mediaType, "+json") ||
		strings.Contains(mediaType, "/json")
}

// ExtensionJSONLD marks an HTML media type whose schema is that of the JSON-LD the page carries, a JSON array of what
// its <script type="application/ld+json"> elements hold, not of the page itself: a client decodes that data from it.
const ExtensionJSONLD = "x-json-ld"

// htmlMediaType is the media type of an HTML page: with the schema of the JSON-LD it carries, if it carries any.
func htmlMediaType(body []byte) (*openapi.MediaType, error) {
	var (
		buf   bytes.Buffer
		items int
	)

	enc := jsontext.NewEncoder(&buf)
	if err := enc.WriteToken(jsontext.BeginArray); err != nil {
		return nil, err
	}

	if err := jsonld.Each(bytes.NewReader(body), func(dec *jsontext.Decoder) error {
		v, err := dec.ReadValue()
		if err != nil {
			return err
		}

		items++

		return enc.WriteValue(v)
	}); err != nil {
		return nil, fmt.Errorf("reading the page's JSON-LD: %w", err)
	}

	if items == 0 {
		return &openapi.MediaType{}, nil
	}

	if err := enc.WriteToken(jsontext.EndArray); err != nil {
		return nil, err
	}

	schema, err := newSchemaFromJSON(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("creating schema from the page's JSON-LD: %w", err)
	}

	return &openapi.MediaType{Schema: schema, Extensions: openapi.Extensions(`{"` + ExtensionJSONLD + `":true}`)}, nil
}
