package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestClone(t *testing.T) {
	original := &configuration{
		BotUserName:            "bot",
		ChannelToPost:          "town-square",
		MessageTemplate:        "hello",
		IncludePrivateChannels: true,
		Mention:                "@channel",
		TeamsToWatch:           "engineering",
	}

	clone := original.Clone()

	assert.Equal(t, original, clone)
	assert.NotSame(t, original, clone)

	// Mutating the clone must not affect the original.
	clone.BotUserName = "other"
	clone.IncludePrivateChannels = false
	assert.Equal(t, "bot", original.BotUserName)
	assert.True(t, original.IncludePrivateChannels)
}

func TestGetConfiguration(t *testing.T) {
	t.Run("returns empty configuration when none set", func(t *testing.T) {
		p := &Plugin{}
		config := p.getConfiguration()
		assert.NotNil(t, config)
		assert.Equal(t, &configuration{}, config)
	})

	t.Run("returns the active configuration", func(t *testing.T) {
		p := &Plugin{}
		active := &configuration{BotUserName: "bot"}
		p.setConfiguration(active)
		assert.Same(t, active, p.getConfiguration())
	})
}

func TestSetConfiguration(t *testing.T) {
	t.Run("replaces the active configuration", func(t *testing.T) {
		p := &Plugin{}
		first := &configuration{BotUserName: "first"}
		second := &configuration{BotUserName: "second"}

		p.setConfiguration(first)
		p.setConfiguration(second)

		assert.Same(t, second, p.getConfiguration())
	})

	t.Run("panics when assigning the same non-empty configuration", func(t *testing.T) {
		p := &Plugin{}
		config := &configuration{BotUserName: "bot"}
		p.setConfiguration(config)

		assert.PanicsWithValue(t, "setConfiguration called with the existing configuration", func() {
			p.setConfiguration(config)
		})
	})
}

func TestOnConfigurationChange(t *testing.T) {
	t.Run("loads configuration from the server", func(t *testing.T) {
		api := &plugintest.API{}
		api.On("LoadPluginConfiguration", mock.AnythingOfType("*main.configuration")).
			Return(nil).
			Run(func(args mock.Arguments) {
				config := args.Get(0).(*configuration)
				config.BotUserName = "loaded-bot"
				config.ChannelToPost = "announcements"
			})

		p := &Plugin{}
		p.SetAPI(api)

		err := p.OnConfigurationChange()
		assert.NoError(t, err)
		assert.Equal(t, "loaded-bot", p.getConfiguration().BotUserName)
		assert.Equal(t, "announcements", p.getConfiguration().ChannelToPost)
	})

	t.Run("returns an error when loading fails", func(t *testing.T) {
		api := &plugintest.API{}
		api.On("LoadPluginConfiguration", mock.AnythingOfType("*main.configuration")).
			Return(errors.New("boom"))

		p := &Plugin{}
		p.SetAPI(api)

		err := p.OnConfigurationChange()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load plugin configuration")
	})
}
