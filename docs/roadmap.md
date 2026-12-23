# Roadmap

Work not yet done. An entry is deleted once it is.

## Go names without the unit

A field named `postedAtMs` of format `date-time-ms` is a `time.Time` in Go, so
its `Ms` says nothing there. An `x-go-name` without it would read better, but
must be the Go name openapi-codegen would make, initialisms and all, which
enrich does not know.
