package repository_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"git.teletypegames.org/engines/warp-engine-cli/app/api"
	"git.teletypegames.org/engines/warp-engine-cli/app/domain"
	"github.com/stretchr/testify/assert"
)

// serveDescriptor answers GET /api/service with the fixture file.
func serveDescriptor(t *testing.T, file string) *httptest.Server {
	body, err := os.ReadFile("../testdata/" + file)
	assert.NoError(t, err)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/service", r.URL.Path)
		w.Write(body)
	}))
}

func TestAuthRepository_Service_Api8HasNoCapabilitiesNorVersion(t *testing.T) {
	server := serveDescriptor(t, "service_api8.json")
	defer server.Close()
	repo := domain.AuthRepository{Client: api.New(server.URL, "", "test")}

	service, err := repo.Service()

	assert.NoError(t, err)
	assert.Equal(t, 8, service.API)
	assert.Len(t, service.Feeds, 6)
	assert.Equal(t, domain.ServiceFeedModel{Key: "wecp", Type: "wecp", Capabilities: []string{}, Platforms: []string{}}, service.Feeds[0])
	assert.Equal(t, "directory", service.Feeds[1].Type)
	assert.Equal(t, []string{"c64"}, service.Feeds[1].Platforms)
	for _, feed := range service.Feeds {
		assert.Empty(t, feed.Capabilities)
		assert.Nil(t, feed.Version)
		assert.Empty(t, feed.Audience)
	}
}

func TestAuthRepository_Service_Api9ReadsAudienceCapabilitiesAndVersion(t *testing.T) {
	server := serveDescriptor(t, "service_api9.json")
	defer server.Close()
	repo := domain.AuthRepository{Client: api.New(server.URL, "", "test")}

	service, err := repo.Service()

	assert.NoError(t, err)
	assert.Equal(t, 9, service.API)
	assert.Len(t, service.Feeds, 8)
	nine, two, one := 9, 2, 1
	assert.Equal(t, domain.ServiceFeedModel{Key: "wecp", Type: "wecp", Audience: "public", Capabilities: []string{"dynamic"}, Version: &nine, Platforms: []string{}}, service.Feeds[0])
	assert.Equal(t, domain.ServiceFeedModel{Key: "c64", Type: "directory", Audience: "public", Capabilities: []string{"static"}, Version: &two, Platforms: []string{"c64"}}, service.Feeds[1])
	assert.Equal(t, domain.ServiceFeedModel{Key: "forks", Type: "forks", Audience: "public", Capabilities: []string{"dynamic", "pushing", "receiving"}, Version: &one, Platforms: []string{}}, service.Feeds[6])
	assert.Equal(t, "activity_pub", service.Feeds[7].Type)
}

func TestServiceModel_UnmarshalJSON_IsTolerant(t *testing.T) {
	service := domain.ServiceModel{}

	err := service.UnmarshalJSON([]byte(`{"api":9,"feeds":[{"key":"x","type":"y","capabilities":"dynamic","version":"2","platforms":["c64",1]},"junk"]}`))

	assert.NoError(t, err)
	assert.Equal(t, 9, service.API)
	assert.Equal(t, []domain.ServiceFeedModel{{Key: "x", Type: "y", Capabilities: []string{}, Platforms: []string{"c64"}}}, service.Feeds)
	assert.Error(t, service.UnmarshalJSON([]byte(`[]`)))
}

func TestServiceModel_UnmarshalJSON_NoFeeds(t *testing.T) {
	service := domain.ServiceModel{}

	assert.NoError(t, service.UnmarshalJSON([]byte(`{"api":{"version":7}}`)))
	assert.Equal(t, 7, service.API)
	assert.Empty(t, service.Feeds)
}
