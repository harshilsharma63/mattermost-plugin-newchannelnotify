package main

import (
	"fmt"
	"strings"
	"sync"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/pluginapi"
)

const (
	// defaultChannelToPost is used when the ChannelToPost setting is left blank.
	defaultChannelToPost = "town-square"

	// mentionNone is the dropdown value meaning "do not mention anyone".
	mentionNone = "None"
)

// Plugin implements the interface expected by the Mattermost server to communicate between the
// server and plugin processes.
type Plugin struct {
	plugin.MattermostPlugin

	// client is the Mattermost server API client.
	client *pluginapi.Client

	// botID is the user id of the bot that posts notifications, resolved in OnActivate.
	botID string

	// configurationLock synchronizes access to the configuration.
	configurationLock sync.RWMutex

	// configuration is the active plugin configuration. Consult getConfiguration and
	// setConfiguration for usage.
	configuration *configuration
}

// OnActivate is invoked when the plugin is activated. If an error is returned, the plugin will be
// deactivated.
func (p *Plugin) OnActivate() error {
	p.client = pluginapi.NewClient(p.API, p.Driver)

	botID, err := p.ensureBot()
	if err != nil {
		return err
	}
	p.botID = botID

	return nil
}

// ChannelHasBeenCreated is invoked after a channel has been created. It posts an announcement about
// the new channel into the configured channel, subject to the plugin's filters.
func (p *Plugin) ChannelHasBeenCreated(_ *plugin.Context, channel *model.Channel) {
	// Never announce direct messages or group messages.
	if channel.Type == model.ChannelTypeDirect || channel.Type == model.ChannelTypeGroup {
		return
	}

	config := p.getConfiguration()

	if channel.Type == model.ChannelTypePrivate && !config.IncludePrivateChannels {
		return
	}

	// If specific teams are being watched, skip channels in any other team.
	if config.TeamsToWatch != "" {
		team, appErr := p.API.GetTeam(channel.TeamId)
		if appErr != nil {
			p.API.LogError(fmt.Sprintf("failed to get team %s: %s", channel.TeamId, appErr.Error()))
			return
		}

		if !containsCaseInsensitive(strings.Split(config.TeamsToWatch, ";"), team.Name) {
			p.API.LogDebug(fmt.Sprintf("team %s is not watched - skipping notification", team.Name))
			return
		}
	}

	channelToPost := config.ChannelToPost
	if channelToPost == "" {
		channelToPost = defaultChannelToPost
	}

	targetChannel, appErr := p.API.GetChannelByName(channel.TeamId, channelToPost, false)
	if appErr != nil {
		p.API.LogError(fmt.Sprintf("failed to find channel %q in team %s: %s", channelToPost, channel.TeamId, appErr.Error()))
		return
	}

	creatorUsername := ""
	if channel.CreatorId != "" {
		creator, creatorErr := p.API.GetUser(channel.CreatorId)
		if creatorErr != nil {
			p.API.LogError(fmt.Sprintf("failed to get channel creator %s: %s", channel.CreatorId, creatorErr.Error()))
			return
		}
		creatorUsername = creator.Username
	}

	message := ConvertMessage(config.MessageTemplate, creatorUsername, channel.Name, channel.DisplayName, channel.Purpose)
	message = prependMention(config.Mention, message)

	post, appErr := p.API.CreatePost(&model.Post{
		ChannelId: targetChannel.Id,
		UserId:    p.botID,
		Message:   message,
	})
	if appErr != nil {
		p.API.LogError(fmt.Sprintf("failed to create notification post: %s", appErr.Error()))
		return
	}

	p.API.LogDebug(fmt.Sprintf("posted new channel notification for %s (post %s)", channel.Name, post.Id))
}

// prependMention places the configured mention in front of the message, unless it is "None".
func prependMention(mention, message string) string {
	mention = strings.TrimSpace(mention)
	if mention == "" || strings.EqualFold(mention, mentionNone) {
		return message
	}

	return mention + " " + message
}

// containsCaseInsensitive reports whether target (trimmed) matches any of items (trimmed),
// comparing case-insensitively.
func containsCaseInsensitive(items []string, target string) bool {
	target = strings.TrimSpace(target)
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item), target) {
			return true
		}
	}

	return false
}
