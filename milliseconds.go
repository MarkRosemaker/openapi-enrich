package enrich

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/MarkRosemaker/openapi"
)

// The unix milliseconds of 2000-01-01 and 2100-01-01: an integer between them, under a name that says it is a time,
// is one in milliseconds. A time in seconds is far below, so it is never taken for one.
const (
	msFrom = 946684800000
	msTo   = 4102444800000
)

// timeWords end the name of a property that holds a point in time.
var timeWords = []string{"at", "date", "time", "timestamp", "ts"}

// msWords end the name of a property that holds milliseconds.
var msWords = []string{"ms", "millis", "milliseconds"}

// millisecondsFormat is the format of an integer v, the value of the property key: date-time-ms where it is a point
// in time in milliseconds, duration-ms where it is milliseconds but no point in time, or else "". A name that says it
// is in milliseconds is believed whatever its value, as a date before 1970 is negative: firstTradeDateMilliseconds is
// a date-time-ms, gmtOffsetMilliseconds a duration-ms. One that only says it is a time, as postedAt, must also hold a
// value from 2000 to 2100, as a time in seconds would not.
func millisecondsFormat(key, v string) openapi.Format {
	words := nameWords(key)
	if len(words) == 0 {
		return ""
	}

	last := words[len(words)-1]

	if slices.Contains(msWords, last) {
		if slices.ContainsFunc(words[:len(words)-1], func(w string) bool { return slices.Contains(timeWords, w) }) {
			return openapi.FormatDateTimeMs
		}

		return openapi.FormatDurationMs
	}

	if !slices.Contains(timeWords, last) {
		return ""
	}

	if n, err := strconv.ParseInt(v, 10, 64); err == nil && msFrom <= n && n < msTo {
		return openapi.FormatDateTimeMs
	}

	return ""
}

// nameWords are the words of a property name, lower-cased: split at what is no letter or digit and before a capital
// that follows a lower-case letter or starts a word after an initialism, as created, at, ms of createdAtMs and gmt,
// offset of GMTOffset.
func nameWords(name string) []string {
	var (
		words []string
		cur   []rune
	)

	runes := []rune(name)
	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}

	for i, r := range runes {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			flush()
			continue
		case unicode.IsUpper(r) && i > 0 && (unicode.IsLower(runes[i-1]) ||
			unicode.IsUpper(runes[i-1]) && i+1 < len(runes) && unicode.IsLower(runes[i+1])):
			flush()
		}

		cur = append(cur, r)
	}

	flush()

	return words
}
