// Picks the UI language from an Accept-Language request header.
//
// Header syntax and quality values: RFC 9110 section 12.5.4 and 12.4.2,
// https://www.rfc-editor.org/rfc/rfc9110#section-12.5.4
// Language ranges are matched by their primary subtag only ("ja-JP" picks "ja"),
// a simplified form of the "basic filtering" in RFC 4647 section 3.3.1.

package ui

import (
	"strconv"
	"strings"
)

// maxAcceptLanguageRanges caps how many ranges of a header are looked at.
const maxAcceptLanguageRanges = 32

// matchAcceptLanguage returns the language in supported that the header prefers most, or ""
// when it names none of them. A range with q=0 is refused, "*" is ignored, and between equal
// quality values the earlier range wins.
func matchAcceptLanguage(header string, supported []string) string {

	best := ""
	bestQ := 0.0

	ranges := strings.Split(header, ",")
	if len(ranges) > maxAcceptLanguageRanges {
		ranges = ranges[:maxAcceptLanguageRanges]
	}

	for _, r := range ranges {

		tag, q, ok := parseLanguageRange(r)
		if !ok || q <= bestQ {
			continue
		}

		primary, _, _ := strings.Cut(tag, "-")

		for _, lang := range supported {
			if strings.EqualFold(primary, lang) {
				best = lang
				bestQ = q
				break
			}
		}
	}

	return best
}

// parseLanguageRange splits one "tag;q=0.8" element into its tag and quality value (1 when
// absent). ok is false for an empty or malformed element.
func parseLanguageRange(element string) (string, float64, bool) {

	tag, params, hasParams := strings.Cut(element, ";")
	tag = strings.TrimSpace(tag)

	if tag == "" || tag == "*" {
		return "", 0, false
	}

	if !hasParams {
		return tag, 1, true
	}

	name, value, found := strings.Cut(strings.TrimSpace(params), "=")
	if !found || !strings.EqualFold(strings.TrimSpace(name), "q") {
		return "", 0, false
	}

	q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || q < 0 || q > 1 {
		return "", 0, false
	}

	return tag, q, true
}
