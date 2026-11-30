package main

import (
	"testing"

	"go.mau.fi/mautrix-discord/database"
	"maunium.net/go/mautrix/id"
)

func TestUpdateSpaceSkipsExistingPortalMode(t *testing.T) {
	const previousSpaceID = "!previous:example.org"

	portal := &Portal{
		Portal: &database.Portal{
			MXID:    "!channel:example.org",
			InSpace: previousSpaceID,
		},
		Guild:  &Guild{Guild: &database.Guild{BridgingMode: database.GuildBridgeIfPortalExists}},
		Parent: &Portal{Portal: &database.Portal{}},
	}

	for _, parentSpaceID := range []id.RoomID{"", "!category:example.org"} {
		portal.Parent.MXID = parentSpaceID
		if portal.updateSpace(nil) || portal.InSpace != previousSpaceID {
			t.Fatalf("updated space in if-portal-exists mode with parent space %q", parentSpaceID)
		}
	}
}
