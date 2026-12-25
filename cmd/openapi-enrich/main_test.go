package main

import (
	"testing"

	"github.com/MarkRosemaker/cassette"
)

func TestTrimResponseBodies(t *testing.T) {
	t.Parallel()

	ias := cassette.Interactions{
		{Response: cassette.Response{Body: cassette.Body(`[1,2,3,4,5]`)}},
		{Response: cassette.Response{Body: cassette.Body(`not json`)}},
		{Response: cassette.Response{}},
	}

	trimmed := trimResponseBodies(ias, 2)

	if got, want := string(trimmed[0].Response.Body), `[1,2]`; got != want {
		t.Errorf("body 0 = %s, want %s", got, want)
	}

	if got, want := string(trimmed[1].Response.Body), `not json`; got != want {
		t.Errorf("non-JSON body should be left alone, got %s, want %s", got, want)
	}

	if trimmed[2].Response.Body != nil {
		t.Errorf("empty body should stay empty, got %s", trimmed[2].Response.Body)
	}

	// enrich learns from these, so a value only a later element holds is not lost
	if got, want := string(ias[0].Response.Body), `[1,2,3,4,5]`; got != want {
		t.Errorf("the body learned from = %s, want it whole, %s", got, want)
	}
}
