# Roadmap

Work not yet done. An entry is deleted once it is.

## Times in seconds, and times as text

`date-time-ms` and `duration-ms` are inferred from an integer's name and value,
but most recorded times are in seconds: LeetCode's `timestamp` and `endTime`,
Yahoo Finance's `regularMarketTime` and `earningsTimestamp`. They need a format
of their own in openapi and openapi-codegen first, which the same rules could
then infer, with a range in seconds. A string that only ever holds such an
integer is the same value, written as text.

## Go names without the unit

A field named `postedAtMs` of format `date-time-ms` is a `time.Time` in Go, so
its `Ms` says nothing there. An `x-go-name` without it would read better, but
must be the Go name openapi-codegen would make, initialisms and all, which
enrich does not know.
