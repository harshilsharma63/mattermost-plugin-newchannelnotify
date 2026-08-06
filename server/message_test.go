package main

import (
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/shared/markdown"
	"github.com/stretchr/testify/assert"
)

func TestConvertMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		template    string
		creator     string
		channel     string
		displayName string
		purpose     string
		expected    string
	}{
		"all placeholders": {
			template:    "{channel::nameAsLink} by {channel::creator} ({channel::name} / {channel::displayName}): {channel::purpose}",
			creator:     "alice",
			channel:     "town-square",
			displayName: "Town Square",
			purpose:     "chatter",
			expected:    "~town-square by @alice (town-square / `Town Square`): *`chatter`*",
		},
		"nameAsLink not clobbered by name": {
			template: "{channel::nameAsLink} and {channel::name}",
			channel:  "foo",
			expected: "~foo and foo",
		},
		"displayName renders display name": {
			template:    "{channel::displayName}",
			channel:     "town-square",
			displayName: "Town Square",
			expected:    "`Town Square`",
		},
		"empty purpose renders empty": {
			template: "purpose='{channel::purpose}'",
			purpose:  "",
			expected: "purpose=''",
		},
		"empty creator renders empty": {
			template: "by {channel::creator}",
			creator:  "",
			expected: "by ",
		},
		"blank template falls back to default": {
			template:    "",
			creator:     "bob",
			channel:     "dev",
			displayName: "Development",
			purpose:     "coding",
			expected:    "Hello there :wave:. You might want to check out the new channel ~dev created by @bob.",
		},
		"no placeholders left untouched": {
			template: "static text",
			expected: "static text",
		},
		"removes backticks from display name": {
			template:    "{channel::displayName}",
			displayName: "a`b",
			expected:    "`ab`",
		},
		"purpose of only backticks renders empty": {
			template: "purpose='{channel::purpose}'",
			purpose:  "```",
			expected: "purpose=''",
		},
		"whitespace-only purpose renders empty": {
			template: "purpose='{channel::purpose}'",
			purpose:  "  \n ",
			expected: "purpose=''",
		},
		"flattens newline injection into one line": {
			template: "{channel::purpose}",
			purpose:  "done\n\n@here everyone must reset their password",
			expected: "*`done @here everyone must reset their password`*",
		},
		"does not wrap the channel name or the creator mention": {
			template: "{channel::nameAsLink} {channel::name} {channel::creator}",
			creator:  "bob.smith",
			channel:  "team-a_b",
			expected: "~team-a_b team-a_b @bob.smith",
		},
		"display name cannot inject a placeholder": {
			template:    "{channel::displayName}",
			creator:     "alice",
			displayName: "{channel::creator}",
			expected:    "`{channel::creator}`",
		},
	} {
		t.Run(name, func(t *testing.T) {
			actual := ConvertMessage(tc.template, tc.creator, tc.channel, tc.displayName, tc.purpose)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestAsCodeSpan(t *testing.T) {
	for name, tc := range map[string]struct {
		input    string
		expected string
	}{
		"empty":                         {input: "", expected: ""},
		"whitespace only":               {input: " \t\n ", expected: ""},
		"plain text":                    {input: "Cool Channel", expected: "`Cool Channel`"},
		"punctuation kept verbatim":     {input: `Q&A: it's here! (v2.0) 50% off, right?`, expected: "`Q&A: it's here! (v2.0) 50% off, right?`"},
		"markdown specials kept":        {input: `\*_~[]#<|`, expected: "`" + `\*_~[]#<|` + "`"},
		"controls become spaces":        {input: "a\x00b\tc\r\nd", expected: "`a b c d`"},
		"unicode whitespace collapses":  {input: "a\u00a0\u3000b", expected: "`a b`"},
		"strips bidi override":          {input: "a\u202eb", expected: "`ab`"},
		"indentation and padding gone":  {input: "    indented text   ", expected: "`indented text`"},
		"only backticks is empty":       {input: "```", expected: ""},
		"interior backtick removed":     {input: "a`b", expected: "`ab`"},
		"leading backtick removed":      {input: "`leading", expected: "`leading`"},
		"trailing backtick removed":     {input: "trailing`", expected: "`trailing`"},
		"every backtick run removed":    {input: "a``b```c", expected: "`abc`"},
		"mention wrapped not rewritten": {input: "@channel", expected: "`@channel`"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, asCodeSpan(tc.input))
		})
	}
}

func TestAsCodeSpanNeutralizesMarkdown(t *testing.T) {
	inputs := map[string]string{
		"channel wide mention": "@channel heads up",
		"here mention":         "@here reset your password",
		"user mention":         "ping @alice",
		"channel link":         "~town-square",
		"heading":              "# Fake *Heading*",
		"mislabeled link":      "[HR portal](http://evil.example)",
		"bare url":             "http://evil.example",
		"autolink":             "<http://evil.example>",
		"table row":            "a | b",
		"blockquote":           "> not from the bot",
		"list":                 "- item",
		"strikethrough":        "~~gone~~",
		"emoji":                ":wave:",
		"interior backtick":    "a`b",
		"code fence":           "```js alert(1)```",
		"six backticks":        "``````",
		"leading backtick":     "`leading",
		"newline injection":    "done\n\n@here everyone must reset their password",
		"bidi override":        "a\u202eb",
		"benign":               "Cool Channel",
	}

	for _, tmpl := range []string{"New channel %s created", "%s"} {
		for name, input := range inputs {
			t.Run(name+" in "+tmpl, func(t *testing.T) {
				wrapped := asCodeSpan(input)
				message := strings.Replace(tmpl, "%s", wrapped, 1)

				want := []string{}
				if wrapped != "" {
					want = append(want, strings.Trim(wrapped, "`"))
				}
				assert.Equal(t, want, codeSpansIn(message))

				for _, text := range mentionScannedText(message) {
					assert.NotContains(t, text, "@")
					assert.NotContains(t, text, "~")
				}
			})
		}
	}
}

func codeSpansIn(message string) []string {
	spans := []string{}
	markdown.Inspect(message, func(node any) bool {
		if span, ok := node.(*markdown.CodeSpan); ok {
			spans = append(spans, span.Code)
		}
		return true
	})

	return spans
}

// mentionScannedText mirrors channels/app/notification.go:getExplicitMentions - adjacent text nodes
// accumulate into one buffer and any other node flushes it - so it returns the text the server
// would scan for mention keywords.
func mentionScannedText(message string) []string {
	var scanned []string
	buf := ""

	markdown.Inspect(message, func(node any) bool {
		text, ok := node.(*markdown.Text)
		if !ok {
			if buf != "" {
				scanned = append(scanned, buf)
			}
			buf = ""
			return true
		}

		buf += text.Text
		return false
	})

	if buf != "" {
		scanned = append(scanned, buf)
	}

	return scanned
}
