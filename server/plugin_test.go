package main

import (
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const (
	testBotID     = "bot-id"
	testTeamID    = "team-id"
	testTargetID  = "target-channel-id"
	testCreatorID = "creator-id"
)

// baseAPI returns a plugintest.API with the log methods stubbed so any path may log freely.
func baseAPI() *plugintest.API {
	api := &plugintest.API{}
	api.On("LogDebug", mock.AnythingOfType("string")).Maybe()
	api.On("LogError", mock.AnythingOfType("string")).Maybe()
	return api
}

func newTestPlugin(api *plugintest.API, config *configuration) *Plugin {
	p := &Plugin{botID: testBotID}
	p.SetAPI(api)
	p.setConfiguration(config)
	return p
}

func defaultConfig() *configuration {
	return &configuration{
		BotUserName:   defaultBotUserName,
		ChannelToPost: "town-square",
		Mention:       mentionNone,
	}
}

func newChannel(channelType model.ChannelType) *model.Channel {
	return &model.Channel{
		Id:          "new-channel-id",
		TeamId:      testTeamID,
		Name:        "cool-channel",
		DisplayName: "Cool Channel",
		Type:        channelType,
		CreatorId:   testCreatorID,
		Purpose:     "be cool",
	}
}

// expectFullPost wires the happy-path lookups (target channel + creator + post creation) and
// returns a pointer that captures the created post.
func expectFullPost(api *plugintest.API) **model.Post {
	captured := new(*model.Post)
	api.On("GetChannelByName", testTeamID, "town-square", false).Return(&model.Channel{Id: testTargetID}, nil)
	api.On("GetUser", testCreatorID).Return(&model.User{Username: "alice"}, nil)
	api.On("CreatePost", mock.AnythingOfType("*model.Post")).
		Return(&model.Post{Id: "post-id"}, nil).
		Run(func(args mock.Arguments) {
			*captured = args.Get(0).(*model.Post)
		})
	return captured
}

func TestChannelHasBeenCreated(t *testing.T) {
	t.Run("public channel posts notification", func(t *testing.T) {
		api := baseAPI()
		captured := expectFullPost(api)

		p := newTestPlugin(api, defaultConfig())
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))

		api.AssertNumberOfCalls(t, "CreatePost", 1)
		post := *captured
		assert.Equal(t, testTargetID, post.ChannelId)
		assert.Equal(t, testBotID, post.UserId)
		assert.Contains(t, post.Message, "~cool-channel")
		assert.Contains(t, post.Message, "@alice")
	})

	t.Run("direct channel is skipped", func(t *testing.T) {
		api := baseAPI()
		p := newTestPlugin(api, defaultConfig())
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeDirect))
		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("group channel is skipped", func(t *testing.T) {
		api := baseAPI()
		p := newTestPlugin(api, defaultConfig())
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeGroup))
		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("private channel skipped when not included", func(t *testing.T) {
		api := baseAPI()
		config := defaultConfig()
		config.IncludePrivateChannels = false

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypePrivate))
		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("private channel posts when included", func(t *testing.T) {
		api := baseAPI()
		expectFullPost(api)
		config := defaultConfig()
		config.IncludePrivateChannels = true

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypePrivate))
		api.AssertNumberOfCalls(t, "CreatePost", 1)
	})

	t.Run("posts when team is in watch list (case-insensitive)", func(t *testing.T) {
		api := baseAPI()
		expectFullPost(api)
		api.On("GetTeam", testTeamID).Return(&model.Team{Name: "Engineering"}, nil)
		config := defaultConfig()
		config.TeamsToWatch = "marketing; engineering"

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))
		api.AssertNumberOfCalls(t, "CreatePost", 1)
	})

	t.Run("skipped when team not in watch list", func(t *testing.T) {
		api := baseAPI()
		api.On("GetTeam", testTeamID).Return(&model.Team{Name: "sales"}, nil)
		config := defaultConfig()
		config.TeamsToWatch = "engineering"

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))
		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("skipped without panic when GetTeam fails", func(t *testing.T) {
		api := baseAPI()
		api.On("GetTeam", testTeamID).Return(nil, &model.AppError{Message: "boom"})
		config := defaultConfig()
		config.TeamsToWatch = "engineering"

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))
		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("skipped when target channel not found", func(t *testing.T) {
		api := baseAPI()
		api.On("GetChannelByName", testTeamID, "town-square", false).Return(nil, &model.AppError{Message: "missing"})

		p := newTestPlugin(api, defaultConfig())
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))
		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("mention is prepended", func(t *testing.T) {
		api := baseAPI()
		captured := expectFullPost(api)
		config := defaultConfig()
		config.Mention = "@channel"

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))

		post := *captured
		assert.True(t, len(post.Message) > len("@channel "))
		assert.Equal(t, "@channel ", post.Message[:len("@channel ")])
	})

	t.Run("creator lookup skipped when CreatorId empty", func(t *testing.T) {
		api := baseAPI()
		api.On("GetChannelByName", testTeamID, "town-square", false).Return(&model.Channel{Id: testTargetID}, nil)
		api.On("CreatePost", mock.AnythingOfType("*model.Post")).Return(&model.Post{Id: "post-id"}, nil)

		channel := newChannel(model.ChannelTypeOpen)
		channel.CreatorId = ""

		p := newTestPlugin(api, defaultConfig())
		p.ChannelHasBeenCreated(nil, channel)

		api.AssertNotCalled(t, "GetUser")
		api.AssertNumberOfCalls(t, "CreatePost", 1)
	})

	t.Run("skipped without panic when GetUser fails", func(t *testing.T) {
		api := baseAPI()
		api.On("GetChannelByName", testTeamID, "town-square", false).Return(&model.Channel{Id: testTargetID}, nil)
		api.On("GetUser", testCreatorID).Return(nil, &model.AppError{Message: "no user"})

		p := newTestPlugin(api, defaultConfig())
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))

		api.AssertNotCalled(t, "CreatePost")
	})

	t.Run("does not panic when CreatePost fails", func(t *testing.T) {
		api := baseAPI()
		api.On("GetChannelByName", testTeamID, "town-square", false).Return(&model.Channel{Id: testTargetID}, nil)
		api.On("GetUser", testCreatorID).Return(&model.User{Username: "alice"}, nil)
		api.On("CreatePost", mock.AnythingOfType("*model.Post")).Return(nil, &model.AppError{Message: "post failed"})

		p := newTestPlugin(api, defaultConfig())
		assert.NotPanics(t, func() {
			p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))
		})
		api.AssertNumberOfCalls(t, "CreatePost", 1)
	})

	t.Run("falls back to default channel when ChannelToPost is blank", func(t *testing.T) {
		api := baseAPI()
		expectFullPost(api)
		config := defaultConfig()
		config.ChannelToPost = ""

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))

		api.AssertCalled(t, "GetChannelByName", testTeamID, defaultChannelToPost, false)
		api.AssertNumberOfCalls(t, "CreatePost", 1)
	})

	t.Run("renders a custom message template", func(t *testing.T) {
		api := baseAPI()
		captured := expectFullPost(api)
		config := defaultConfig()
		config.MessageTemplate = "New: {channel::name} by {channel::creator}"

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))

		post := *captured
		assert.Equal(t, "New: cool-channel by @alice", post.Message)
	})

	t.Run("neutralizes markdown from the channel display name and purpose", func(t *testing.T) {
		api := baseAPI()
		captured := expectFullPost(api)
		config := defaultConfig()
		config.MessageTemplate = "{channel::displayName}: {channel::purpose}"

		channel := newChannel(model.ChannelTypeOpen)
		channel.DisplayName = "# Fake *Heading*"
		channel.Purpose = "[HR portal](http://evil.example)\n@channel and more"

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, channel)

		api.AssertNumberOfCalls(t, "CreatePost", 1)
		post := *captured
		assert.Equal(t, "`# Fake *Heading*`: *`[HR portal](http://evil.example) @channel and more`*", post.Message)
	})

	t.Run("posts to all teams when watch list is empty", func(t *testing.T) {
		api := baseAPI()
		expectFullPost(api)
		config := defaultConfig()
		config.TeamsToWatch = ""

		p := newTestPlugin(api, config)
		p.ChannelHasBeenCreated(nil, newChannel(model.ChannelTypeOpen))

		api.AssertNotCalled(t, "GetTeam")
		api.AssertNumberOfCalls(t, "CreatePost", 1)
	})
}
