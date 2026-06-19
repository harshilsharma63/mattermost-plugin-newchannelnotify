package main

import (
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/pkg/errors"
)

const (
	// defaultBotUserName is used when the BotUserName setting is left blank.
	defaultBotUserName = "newchannelbot"

	botDisplayName = "New Channel Bot"
	botDescription = "Announces newly created channels."
)

// ensureBot creates (or reuses) the bot account used to post notifications and returns its user id.
func (p *Plugin) ensureBot() (string, error) {
	botUserName := p.getConfiguration().BotUserName
	if botUserName == "" {
		botUserName = defaultBotUserName
	}

	botID, err := p.client.Bot.EnsureBot(&model.Bot{
		Username:    botUserName,
		DisplayName: botDisplayName,
		Description: botDescription,
	})
	if err != nil {
		return "", errors.Wrap(err, "failed to ensure bot user")
	}

	return botID, nil
}
