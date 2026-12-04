module github.com/MarkRosemaker/openapi-enrich

go 1.27

require (
	github.com/MarkRosemaker/cassette v0.0.0-20261204161455-66653c8bc940
	github.com/MarkRosemaker/errpath v0.0.0-20261204161426-8a020848f27e
	github.com/MarkRosemaker/openapi v0.0.0-20261204161533-991f487ea0b5
	github.com/MarkRosemaker/openapi-edit v0.0.0-20261204161622-8740e0d919d3
	github.com/MarkRosemaker/openapi-merge v0.0.0-20261204161621-d9e75d0bb7c7
	github.com/ettle/strcase v0.2.0
	github.com/go-api-libs/types v0.0.0-20261204161426-6197b1a356ee
)

require (
	cloud.google.com/go v0.123.0 // indirect
	github.com/MarkRosemaker/json2yaml v0.0.0-20261204161427-cf0ccbe8a6a1 // indirect
	github.com/MarkRosemaker/jsonutil v0.0.0-20261204161428-cf407c45971b // indirect
	github.com/MarkRosemaker/ordmap v0.0.0-20261204161443-8f1fb63f5f03 // indirect
	github.com/MarkRosemaker/yaml v0.0.0-20261204161450-c61f0496ce87 // indirect
	github.com/MarkRosemaker/yaml2json v0.0.0-20261204161427-500b828157d3 // indirect
	golang.org/x/exp v0.0.0-20261201173642-769317750722 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/MarkRosemaker/openapi => ../openapi

replace github.com/MarkRosemaker/openapi-merge => ../openapi-merge
