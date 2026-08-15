package openrouter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatAPIErrorRedactsAPIKey(t *testing.T) {
	const apiKey = "sk-or-v1-secret"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"bad key sk-or-v1-secret"}}`, http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)

	client := NewClient(apiKey)
	client.BaseURL = server.URL

	_, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}}, DefaultModel)
	if err == nil {
		t.Fatal("expected error")
	}

	message := err.Error()
	if strings.Contains(message, apiKey) {
		t.Fatalf("error leaked API key: %q", message)
	}
	if !strings.Contains(message, "[redacted]") {
		t.Fatalf("error = %q, want redacted marker", message)
	}
}
