package main

import (
	"context"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/require"

	"go.mau.fi/mautrix-discord/config"
)

func TestSuppressDiscordLinkPreviews(t *testing.T) {
	const url = "https://x.com/example/status/123"
	cfg := &config.Config{}
	portal := &Portal{bridge: &DiscordBridge{Config: cfg}}
	msg := &discordgo.Message{
		Content: url,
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

	cfg.Bridge.SuppressDiscordLinkPreviews = true
	converted = portal.convertDiscordTextMessage(context.Background(), nil, msg)
	require.NotNil(t, converted)
	require.Empty(t, converted.Extra["com.beeper.linkpreviews"])
	require.Contains(t, converted.Content.Body, url)
	require.Contains(t, converted.Content.FormattedBody, "Rich embed")
}
