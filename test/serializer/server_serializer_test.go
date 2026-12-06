package serializer_test

import (
	"testing"

	"git.teletypegames.org/engines/warp-engine-cli/app/cli"
	"git.teletypegames.org/engines/warp-engine-cli/app/domain"
	"github.com/stretchr/testify/assert"
)

func TestFeedLines_Filled(t *testing.T) {
	nine := 9
	feeds := []domain.ServiceFeedModel{
		{Key: "wecp", Type: "wecp", Capabilities: []string{"dynamic"}, Version: &nine, Platforms: []string{}},
		{Key: "c64", Type: "directory", Capabilities: []string{}, Platforms: []string{"c64"}},
	}

	assert.Equal(t, "wecp  wecp  dynamic  v9  -\nc64  directory  -  -  c64", cli.FeedLines(feeds))
}

func TestFeedLines_Empty(t *testing.T) {
	assert.Equal(t, "-", cli.FeedLines(nil))
}

func TestServerSerializer_ModelToRecord_HasTheFeeds(t *testing.T) {
	record := cli.ServerSerializer{}.ModelToRecord(domain.ServerModel{API: 9, Feeds: []domain.ServiceFeedModel{{Key: "wecp", Type: "wecp"}}}, "https://games.example.org")

	assert.Equal(t, "Feeds", record[len(record)-1].Name)
	assert.Equal(t, "wecp  wecp  -  -  -", record[len(record)-1].Value)
}
