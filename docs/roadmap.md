# Roadmap

Work not yet done. An entry is deleted once it is.

## Times and durations in milliseconds

openapi-codegen decodes an integer of format `date-time-ms` as a `time.Time`
and one of format `duration-ms` as a `time.Duration`, but each such format is
written by hand today, as for snapchat-unofficial's `postedAt`. An integer
could earn one from what it is called and what it holds: `date-time-ms` where
its name ends in `At`, `Time`, `Timestamp` or `Ms` and every value falls in
the years a recording could hold, `duration-ms` where its name says it is a
duration and the values are far below that. Either could also give an
`x-go-name` without the `Ms`, which the Go type makes plain. A string that
only ever holds such an integer is the same value, written as text.
