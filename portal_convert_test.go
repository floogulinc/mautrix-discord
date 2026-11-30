package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/require"
	"maunium.net/go/mautrix/event"

	"go.mau.fi/mautrix-discord/config"
)

func TestSuppressDiscordLinkPreviews(t *testing.T) {
	const url = "https://x.com/example/status/123"
	cfg := &config.Config{}
	portal := &Portal{bridge: &DiscordBridge{Config: cfg}}
	msg := &discordgo.Message{
		Content: url,
		Author:  &discordgo.User{Bot: true},
		Embeds: []*discordgo.MessageEmbed{
			{Type: discordgo.EmbedTypeArticle, URL: url, Title: "Post preview"},
			{Type: discordgo.EmbedTypeRich, Title: "Rich embed"},
		},
	}

	converted := portal.convertDiscordTextMessage(context.Background(), nil, msg)
	require.NotNil(t, converted)
	previews := converted.Extra["com.beeper.linkpreviews"].([]*BeeperLinkPreview)
	require.Len(t, previews, 1)
	require.Equal(t, url, previews[0].MatchedURL)
	require.NotContains(t, converted.Extra, "m.url_previews")

	cfg.Bridge.SuppressDiscordLinkPreviews = true
	converted = portal.convertDiscordTextMessage(context.Background(), nil, msg)
	require.NotNil(t, converted)
	encodedContent, err := json.Marshal(&event.Content{Parsed: converted.Content, Raw: converted.Extra})
	require.NoError(t, err)
	var wireContent map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encodedContent, &wireContent))
	require.Equal(t, "[]", string(wireContent["com.beeper.linkpreviews"]))
	require.Equal(t, "[]", string(wireContent["m.url_previews"]))
	require.Contains(t, converted.Content.Body, url)
	require.Contains(t, converted.Content.FormattedBody, "Rich embed")
}

func TestSuppressDiscordRichLinkCard(t *testing.T) {
	const url = "https://x.com/example/status/123"
	cfg := &config.Config{}
	portal := &Portal{bridge: &DiscordBridge{Config: cfg}}
	msg := &discordgo.Message{
		Content: url,
		Author:  &discordgo.User{},
		Embeds: []*discordgo.MessageEmbed{{
			Type:        discordgo.EmbedTypeRich,
			Description: "Post text in a rich embed",
			Footer:      &discordgo.MessageEmbedFooter{Text: "X"},
		}},
	}
	converted := portal.convertDiscordTextMessage(context.Background(), nil, msg)
	require.Contains(t, converted.Content.FormattedBody, `class="discord-embed"`)

	cfg.Bridge.SuppressDiscordLinkPreviews = true
	// Thumbnail uploads must also be skipped, before the embed reaches the renderer.
	msg.Embeds[0].Image = &discordgo.MessageEmbedImage{ProxyURL: "https://images.example.org/preview.jpg"}
	converted = portal.convertDiscordTextMessage(context.Background(), nil, msg)
	require.Equal(t, url, converted.Content.Body)
	require.NotContains(t, converted.Content.FormattedBody, "discord-embed")
}

func TestIsSuppressedPreviewUpdate(t *testing.T) {
	const url = "https://fixvx.com/example/status/123"
	original := &discordgo.Message{Content: url, Author: &discordgo.User{}}
	update := &discordgo.Message{Embeds: []*discordgo.MessageEmbed{
		{Type: discordgo.EmbedTypeRich, URL: url},
	}}
	require.True(t, isSuppressedPreviewUpdate(original, update))

	editedAt := time.Now()
	update.EditedTimestamp = &editedAt
	require.False(t, isSuppressedPreviewUpdate(original, update))
	update.EditedTimestamp = nil

	original.Embeds = []*discordgo.MessageEmbed{{Type: discordgo.EmbedTypeRich}}
	original.Author.Bot = true
	update.Embeds[0].Type = discordgo.EmbedTypeArticle
	require.False(t, isSuppressedPreviewUpdate(original, update))

	original.Embeds = nil
	update.Embeds[0].Type = discordgo.EmbedTypeGifv
	update.Embeds[0].Video = &discordgo.MessageEmbedVideo{}
	require.False(t, isSuppressedPreviewUpdate(original, update))
}
