package registry_client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"kuack-node/pkg/registry_client"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClientAndGetRegistryURL(t *testing.T) {
	t.Parallel()

	client := registry_client.NewClient("http://kuack-registry:8080")
	require.NotNil(t, client)
	assert.Equal(t, "http://kuack-registry:8080", client.GetRegistryURL())
}

func TestResolveWasmConfigSuccess(t *testing.T) {
	t.Parallel()

	expected := &registry_client.WasmConfig{
		Type:       "wasi",
		Path:       "/app.wasm",
		Variant:    "wasm32/wasi",
		Env:        []string{"FOO=bar"},
		Entrypoint: []string{"/app.wasm"},
		Cmd:        []string{"--serve"},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/resolve", r.URL.Path)
		assert.Equal(t, "ghcr.io/kuack-io/example:latest", r.URL.Query().Get("image"))

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(expected))
	}))
	t.Cleanup(server.Close)

	client := registry_client.NewClient(server.URL)
	got, err := client.ResolveWasmConfig(context.Background(), "ghcr.io/kuack-io/example:latest")

	require.NoError(t, err)
	assert.Equal(t, expected, got)
}

func TestResolveWasmConfigErrors(t *testing.T) {
	t.Parallel()

	t.Run("non-200 status", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "not found", http.StatusNotFound)
		}))
		t.Cleanup(server.Close)

		client := registry_client.NewClient(server.URL)
		got, err := client.ResolveWasmConfig(context.Background(), "missing:latest")

		require.ErrorIs(t, err, registry_client.ErrRegistryStatus)
		assert.Nil(t, got)
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte("{invalid"))
			require.NoError(t, err)
		}))
		t.Cleanup(server.Close)

		client := registry_client.NewClient(server.URL)
		got, err := client.ResolveWasmConfig(context.Background(), "bad-json:latest")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to decode config")
		assert.Nil(t, got)
	})

	t.Run("unreachable server", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		serverURL := server.URL
		server.Close()

		client := registry_client.NewClient(serverURL)
		got, err := client.ResolveWasmConfig(context.Background(), "example:latest")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to call registry resolve")
		assert.Nil(t, got)
	})

	t.Run("invalid request url", func(t *testing.T) {
		t.Parallel()

		client := registry_client.NewClient("http://[::1]:badport")
		got, err := client.ResolveWasmConfig(context.Background(), "example:latest")

		require.Error(t, err)
		assert.Nil(t, got)
	})
}
