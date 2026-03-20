package http_test

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"kuack-node/pkg/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPublicServer_RoutesAgentWebSocket(t *testing.T) {
	t.Parallel()

	mockProvider := new(http.MockAgentManager)
	server, err := http.NewPublicServer(0, "test-token", mockProvider)
	require.NoError(t, err)
	require.NotNil(t, server)

	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)

	req, err := nethttp.NewRequestWithContext(context.Background(), nethttp.MethodGet, ts.URL+"/", nil)
	require.NoError(t, err)

	resp, err := ts.Client().Do(req)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = resp.Body.Close()
	})

	// Plain HTTP GET without WebSocket upgrade headers is rejected by the WebSocket handler.
	assert.Equal(t, nethttp.StatusBadRequest, resp.StatusCode)
}
