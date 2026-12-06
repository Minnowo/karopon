// Tests for picking the UI language from an Accept-Language header.

package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var testLanguages = []string{"en", "ja"}

func TestMatchAcceptLanguage(t *testing.T) {

	cases := []struct {
		header string
		want   string
	}{
		{"", ""},
		{"ja", "ja"},
		{"ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7", "ja"},
		{"en-US,en;q=0.9,ja;q=0.8", "en"},
		{"fr-FR,fr;q=0.9,ja;q=0.5", "ja"},
		{"fr, de", ""},
		{"en;q=0.5, JA-jp;q=0.6", "ja"},
		{"ja;q=0, en;q=0.1", "en"},
		{"ja;q=0", ""},
		{"*", ""},
		{"en;q=0.5, ja;q=0.5", "en"},
		{"ja;q=abc, en", "en"},
		{"ja;q=2, en;q=0.1", "en"},
		{" ja ; q = 0.8 ,en;q=0.7", "ja"},
		{",,;q=1,", ""},
	}

	for _, c := range cases {
		assert.Equal(t, c.want, matchAcceptLanguage(c.header, testLanguages), "header %q", c.header)
	}
}
