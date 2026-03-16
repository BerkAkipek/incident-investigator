package adviser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGeminiProviderGenerateBuildsExpectedRequestAndParsesResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want %s", r.Method, http.MethodPost)
		}
		if r.URL.Path != "/v1beta/models/gemini-test:generateContent" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("key") != "secret-key" {
			t.Fatalf("key = %q", r.URL.Query().Get("key"))
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}

		system, ok := payload["system_instruction"].(map[string]any)
		if !ok {
			t.Fatal("system_instruction missing")
		}
		parts, ok := system["parts"].([]any)
		if !ok || len(parts) != 1 {
			t.Fatalf("system parts = %#v", system["parts"])
		}
		generationConfig, ok := payload["generationConfig"].(map[string]any)
		if !ok {
			t.Fatal("generationConfig missing")
		}
		if generationConfig["responseMimeType"] != "application/json" {
			t.Fatalf("responseMimeType = %#v", generationConfig["responseMimeType"])
		}
		schema, ok := generationConfig["responseJsonSchema"].(map[string]any)
		if !ok {
			t.Fatal("responseJsonSchema missing")
		}
		if schema["type"] != "object" {
			t.Fatalf("schema.type = %#v", schema["type"])
		}
		required, ok := schema["required"].([]any)
		if !ok || len(required) == 0 {
			t.Fatalf("schema.required = %#v", schema["required"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates":[
				{"content":{"parts":[{"text":"{\"status\":\"ready\",\"summary\":\"ok\",\"confidence\":0.9,\"hypotheses\":[],\"recommended_actions\":[],\"evidence_gaps\":[],\"cited_event_ids\":[]}"}]}}
			]
		}`))
	}))
	defer server.Close()

	provider, err := NewGeminiProvider("secret-key",
		WithGeminiBaseURL(server.URL),
		WithGeminiModel("gemini-test"),
		WithGeminiHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("NewGeminiProvider() error = %v", err)
	}

	result, err := provider.Generate(context.Background(), Prompt{
		System: "system prompt",
		User:   "user payload",
	})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if !strings.Contains(result, `"status":"ready"`) {
		t.Fatalf("Generate() = %q", result)
	}
}

func TestGeminiProviderGenerateReturnsAPIErrorDetails(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"bad request"}}`))
	}))
	defer server.Close()

	provider, err := NewGeminiProvider("secret-key",
		WithGeminiBaseURL(server.URL),
		WithGeminiHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("NewGeminiProvider() error = %v", err)
	}

	_, err = provider.Generate(context.Background(), Prompt{System: "x", User: "y"})
	if err == nil {
		t.Fatal("Generate() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "bad request") {
		t.Fatalf("error = %v, want API message", err)
	}
}
