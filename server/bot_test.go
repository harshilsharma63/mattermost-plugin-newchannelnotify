package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/mattermost/mattermost/server/public/pluginapi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// botReadyAPI wires the API calls that pluginapi.EnsureBot relies on: a server-version check,
// the cluster mutex (KVSetWithOptions) and the bot-user creation.
func botReadyAPI() *plugintest.API {
	api := baseAPI()
	api.On("GetServerVersion").Return("7.0.0")
	api.On("KVSetWithOptions", mock.AnythingOfType("string"), mock.Anything, mock.AnythingOfType("model.PluginKVSetOptions")).
		Return(true, nil)
	return api
}

func TestOnActivate(t *testing.T) {
	t.Run("resolves and stores the bot id", func(t *testing.T) {
		api := botReadyAPI()
		api.On("EnsureBotUser", mock.AnythingOfType("*model.Bot")).Return(testBotID, nil)

		p := &Plugin{}
		p.SetAPI(api)
		p.setConfiguration(defaultConfig())

		err := p.OnActivate()
		assert.NoError(t, err)
		assert.Equal(t, testBotID, p.botID)
	})

	t.Run("returns an error when the bot cannot be ensured", func(t *testing.T) {
		api := botReadyAPI()
		api.On("EnsureBotUser", mock.AnythingOfType("*model.Bot")).
			Return("", &model.AppError{Message: "cannot create bot"})

		p := &Plugin{}
		p.SetAPI(api)
		p.setConfiguration(defaultConfig())

		err := p.OnActivate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to ensure bot user")
	})
}

func TestEnsureBot(t *testing.T) {
	t.Run("uses the configured bot username", func(t *testing.T) {
		api := botReadyAPI()
		var ensured *model.Bot
		api.On("EnsureBotUser", mock.AnythingOfType("*model.Bot")).
			Return(testBotID, nil).
			Run(func(args mock.Arguments) {
				ensured = args.Get(0).(*model.Bot)
			})

		config := defaultConfig()
		config.BotUserName = "custombot"

		p := newTestPlugin(api, config)
		p.client = pluginapi.NewClient(p.API, p.Driver)

		botID, err := p.ensureBot()
		assert.NoError(t, err)
		assert.Equal(t, testBotID, botID)
		assert.Equal(t, "custombot", ensured.Username)
		assert.Equal(t, botDisplayName, ensured.DisplayName)
		assert.Equal(t, botDescription, ensured.Description)
	})

	t.Run("falls back to the default bot username when blank", func(t *testing.T) {
		api := botReadyAPI()
		var ensured *model.Bot
		api.On("EnsureBotUser", mock.AnythingOfType("*model.Bot")).
			Return(testBotID, nil).
			Run(func(args mock.Arguments) {
				ensured = args.Get(0).(*model.Bot)
			})

		config := defaultConfig()
		config.BotUserName = ""

		p := newTestPlugin(api, config)
		p.client = pluginapi.NewClient(p.API, p.Driver)

		_, err := p.ensureBot()
		assert.NoError(t, err)
		assert.Equal(t, defaultBotUserName, ensured.Username)
	})
}
