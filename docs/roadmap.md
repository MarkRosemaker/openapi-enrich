# Roadmap

Work not yet done. An entry is deleted once it is.

## Times as text

A string that only ever holds a time in unix seconds or milliseconds, as
`"1795035600"`, is the same value as the integer, written as text. It could take
the same format, once openapi-codegen reads it from a string.

## Go names without the unit

A field named `postedAtMs` of format `date-time-ms` is a `time.Time` in Go, so
its `Ms` says nothing there. An `x-go-name` without it would read better, but
must be the Go name openapi-codegen would make, initialisms and all, which
enrich does not know.
