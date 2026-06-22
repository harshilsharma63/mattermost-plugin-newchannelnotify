package main

import (
	"testing"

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
			expected:    "~town-square by @alice (town-square / Town Square): *chatter*",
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
			expected:    "Town Square",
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
			expected:    "Hello there :wave:. You might want to check out the new channel ~dev created by @bob. Development's purpose is '*coding*'",
		},
		"no placeholders left untouched": {
			template: "static text",
			expected: "static text",
		},
	} {
		t.Run(name, func(t *testing.T) {
			actual := ConvertMessage(tc.template, tc.creator, tc.channel, tc.displayName, tc.purpose)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
