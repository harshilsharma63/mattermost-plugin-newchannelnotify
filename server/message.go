package main

import "strings"

// defaultMessageTemplate is used when the MessageTemplate setting is left blank.
const defaultMessageTemplate = "Hello there :wave:. You might want to check out the new channel {channel::nameAsLink} created by {channel::creator}. {channel::displayName}'s purpose is '{channel::purpose}'"

// ConvertMessage renders the message template, substituting the supported placeholders:
//
//	{channel::nameAsLink} -> the channel name as a Mattermost link (~name)
//	{channel::name}       -> the channel name (URL handle)
//	{channel::displayName} -> the channel display name
//	{channel::creator}    -> the channel creator's name as a mention (@username)
//	{channel::purpose}    -> the channel purpose, bolded if present
//
// An empty template falls back to defaultMessageTemplate.
func ConvertMessage(messageTemplate, channelCreator, channelName, channelDisplayName, channelPurpose string) string {
	if strings.TrimSpace(messageTemplate) == "" {
		messageTemplate = defaultMessageTemplate
	}

	creatorMention := ""
	if channelCreator != "" {
		creatorMention = "@" + channelCreator
	}

	purpose := channelPurpose
	if purpose != "" {
		purpose = "*" + purpose + "*"
	}

	// Order matters: {channel::nameAsLink} must precede {channel::name} so the longer
	// placeholder is matched first and not clobbered by the shorter one.
	replacer := strings.NewReplacer(
		"{channel::nameAsLink}", "~"+channelName,
		"{channel::displayName}", channelDisplayName,
		"{channel::creator}", creatorMention,
		"{channel::name}", channelName,
		"{channel::purpose}", purpose,
	)

	return replacer.Replace(messageTemplate)
}
