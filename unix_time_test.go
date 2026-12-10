package enrich

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestUnixTimeFormat(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		key, value string
		want       openapi.Format
	}{
		// recorded: habitica, ibkr, snapchat, yahoo-finance
		{"date", "1484248053486", openapi.FormatDateTimeMs},
		{"timestamp", "1795619686000", openapi.FormatDateTimeMs},
		{"postedAtMs", "1796406625417", openapi.FormatDateTimeMs},
		{"firstTradeDateMilliseconds", "-252322200000", openapi.FormatDateTimeMs},
		{"gmtOffSetMilliseconds", "-18000000", openapi.FormatDurationMs},
		// seconds, recorded by ibkr, leetcode and yahoo-finance, are a date-time
		{"timestamp", "1796524200", openapi.FormatDateTime},
		{"regularMarketTime", "1795035600", openapi.FormatDateTime},
		{"endTime", "1796529600", openapi.FormatDateTime},
		{"dividendDate", "1605484800", openapi.FormatDate},
		{"expirationDate", "1799366400", openapi.FormatDate},
		{"expirationDate", "1799366401", openapi.FormatDateTime},
		{"date", "1484248053486", openapi.FormatDateTimeMs},
		{"createdAtSeconds", "0", openapi.FormatDateTime},
		{"estimated_wait_seconds", "0", ""},
		// nor is what only says it is a time and holds no time
		{"time", "18", ""},
		{"created_at", "0", ""},
		{"timeout_ms", "30000", openapi.FormatDurationMs},
		{"updated_at_ms", "0", openapi.FormatDateTimeMs},
		{"count", "1795619686000", ""},
		{"duration", "446", ""},
	} {
		if got := unixTimeFormat(tc.key, tc.value); got != tc.want {
			t.Errorf("unixTimeFormat(%q, %s) = %q, want %q", tc.key, tc.value, got, tc.want)
		}
	}
}

func TestNameWords(t *testing.T) {
	t.Parallel()

	for name, want := range map[string][]string{
		"createdAtMs":    {"created", "at", "ms"},
		"GMTOffset":      {"gmt", "offset"},
		"updated_at_ms":  {"updated", "at", "ms"},
		"vol_24hr":       {"vol", "24hr"},
		"snapshotTimeTS": {"snapshot", "time", "ts"},
		"":               nil,
	} {
		if got := nameWords(name); !slices.Equal(got, want) {
			t.Errorf("nameWords(%q) = %q, want %q", name, got, want)
		}
	}
}
