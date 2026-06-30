package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrependMention(t *testing.T) {
	for name, tc := range map[string]struct {
		mention  string
		message  string
		expected string
	}{
		"prepends a mention":           {"@channel", "hello", "@channel hello"},
		"trims surrounding whitespace": {"  @here  ", "hello", "@here hello"},
		"empty mention left untouched": {"", "hello", "hello"},
		"None left untouched":          {"None", "hello", "hello"},
		"none is case-insensitive":     {"none", "hello", "hello"},
		"NONE left untouched":          {"NONE", "hello", "hello"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, prependMention(tc.mention, tc.message))
		})
	}
}

func TestContainsCaseInsensitive(t *testing.T) {
	for name, tc := range map[string]struct {
		items    []string
		target   string
		expected bool
	}{
		"exact match":              {[]string{"engineering", "sales"}, "engineering", true},
		"case-insensitive match":   {[]string{"Engineering"}, "engineering", true},
		"match with whitespace":    {[]string{" engineering "}, "engineering", true},
		"target with whitespace":   {[]string{"engineering"}, " engineering ", true},
		"no match":                 {[]string{"engineering"}, "sales", false},
		"empty items no match":     {[]string{}, "engineering", false},
		"empty target in nonempty": {[]string{"engineering"}, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, containsCaseInsensitive(tc.items, tc.target))
		})
	}
}
