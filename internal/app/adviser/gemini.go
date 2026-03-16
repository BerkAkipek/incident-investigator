package adviser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultGeminiModel   = "gemini-2.5-flash"
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com"
)

type httpClient interface {
	Do(*http.Request) (*http.Response, error)
}

type GeminiProvider struct {
	apiKey  string
	model   string
	baseURL string
	client  httpClient
}

type GeminiOption func(*GeminiProvider)

func WithGeminiHTTPClient(client httpClient) GeminiOption {
	return func(provider *GeminiProvider) {
		if client != nil {
			provider.client = client
		}
	}
}

func WithGeminiModel(model string) GeminiOption {
	return func(provider *GeminiProvider) {
		if strings.TrimSpace(model) != "" {
			provider.model = strings.TrimSpace(model)
		}
	}
}

func WithGeminiBaseURL(baseURL string) GeminiOption {
	return func(provider *GeminiProvider) {
		if strings.TrimSpace(baseURL) != "" {
			provider.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
		}
	}
}

func NewGeminiProvider(apiKey string, options ...GeminiOption) (*GeminiProvider, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("gemini api key is required")
	}

	provider := &GeminiProvider{
		apiKey:  strings.TrimSpace(apiKey),
		model:   defaultGeminiModel,
		baseURL: defaultGeminiBaseURL,
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}

	for _, option := range options {
		if option != nil {
			option(provider)
		}
	}

	return provider, nil
}

type geminiGenerateRequest struct {
	SystemInstruction geminiContent          `json:"system_instruction"`
	Contents          []geminiContent        `json:"contents"`
	GenerationConfig  geminiGenerationConfig `json:"generationConfig"`
}

type geminiGenerationConfig struct {
	ResponseMIMEType   string         `json:"responseMimeType"`
	ResponseJSONSchema map[string]any `json:"responseJsonSchema"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerateResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
	Error      *geminiAPIError   `json:"error,omitempty"`
}

type geminiCandidate struct {
	Content geminiContent `json:"content"`
}

type geminiAPIError struct {
	Message string `json:"message"`
}

func (p *GeminiProvider) Generate(ctx context.Context, prompt Prompt) (string, error) {
	payload := geminiGenerateRequest{
		SystemInstruction: geminiContent{
			Parts: []geminiPart{{Text: prompt.System}},
		},
		Contents: []geminiContent{{
			Role:  "user",
			Parts: []geminiPart{{Text: prompt.User}},
		}},
		GenerationConfig: geminiGenerationConfig{
			ResponseMIMEType:   "application/json",
			ResponseJSONSchema: chatResponseSchema(),
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal gemini request: %w", err)
	}

	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent?key=%s", p.baseURL, p.model, p.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call gemini: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read gemini response: %w", err)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		var failure geminiGenerateResponse
		if json.Unmarshal(responseBody, &failure) == nil && failure.Error != nil && strings.TrimSpace(failure.Error.Message) != "" {
			return "", fmt.Errorf("gemini returned %s: %s", resp.Status, failure.Error.Message)
		}
		return "", fmt.Errorf("gemini returned %s", resp.Status)
	}

	var decoded geminiGenerateResponse
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return "", fmt.Errorf("decode gemini response: %w", err)
	}

	if len(decoded.Candidates) == 0 {
		return "", fmt.Errorf("gemini response contained no candidates")
	}

	var builder strings.Builder
	for _, part := range decoded.Candidates[0].Content.Parts {
		builder.WriteString(part.Text)
	}

	result := strings.TrimSpace(builder.String())
	if result == "" {
		return "", fmt.Errorf("gemini response contained empty text")
	}

	return result, nil
}

func chatResponseSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"status": map[string]any{
				"type":        "string",
				"enum":        []string{string(ResponseStatusReady), string(ResponseStatusNeedsMoreEvidence), string(ResponseStatusBlocked)},
				"description": "Overall adviser state for the incident response.",
			},
			"summary": map[string]any{
				"type":        "string",
				"description": "Required plain-text incident summary. Must never be empty.",
			},
			"confidence": map[string]any{
				"type":        "number",
				"minimum":     0,
				"maximum":     1,
				"description": "Confidence score between 0 and 1.",
			},
			"hypotheses": map[string]any{
				"type":        "array",
				"description": "Array of hypothesis objects. Never return a string or null.",
				"maxItems":    3,
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{
							"type":        "string",
							"description": "Stable hypothesis identifier.",
						},
						"title": map[string]any{
							"type":        "string",
							"description": "Short hypothesis title.",
						},
						"confidence": map[string]any{
							"type":        "number",
							"minimum":     0,
							"maximum":     1,
							"description": "Hypothesis confidence score between 0 and 1.",
						},
						"category": map[string]any{
							"type":        "string",
							"enum":        []string{string(HypothesisCategoryDeployment), string(HypothesisCategoryInfra), string(HypothesisCategoryRestart), string(HypothesisCategoryErrors), string(HypothesisCategoryTests), string(HypothesisCategoryAlerting), string(HypothesisCategoryAnomaly), string(HypothesisCategoryUnknown)},
							"description": "Incident hypothesis category.",
						},
						"rationale": map[string]any{
							"type":        "string",
							"description": "Concrete explanation grounded in the supplied evidence.",
						},
						"supporting_signals": map[string]any{
							"type":        "array",
							"description": "Signal names supporting this hypothesis.",
							"items": map[string]any{
								"type": "string",
							},
						},
						"supporting_event_ids": map[string]any{
							"type":        "array",
							"description": "Event IDs that support this hypothesis. Use only IDs from allowed_event_ids. Never return hypothesis IDs, action IDs, placeholders, or invented identifiers.",
							"items": map[string]any{
								"type": "string",
							},
						},
					},
					"required": []string{"id", "title", "confidence", "category", "rationale", "supporting_signals", "supporting_event_ids"},
				},
			},
			"recommended_actions": map[string]any{
				"type":        "array",
				"description": "Array of recommended action objects. Never return a string or null.",
				"maxItems":    3,
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{
							"type": "string",
						},
						"priority": map[string]any{
							"type":        "string",
							"enum":        []string{string(ActionPriorityCritical), string(ActionPriorityHigh), string(ActionPriorityMedium), string(ActionPriorityLow)},
							"description": "Operational priority for the action.",
						},
						"action": map[string]any{
							"type":        "string",
							"description": "Concrete operational step to take next.",
						},
						"reason": map[string]any{
							"type":        "string",
							"description": "Why this action is recommended.",
						},
						"target": map[string]any{
							"type":        []string{"string", "null"},
							"description": "Optional target identifier for the action.",
						},
						"related_ids": map[string]any{
							"type":        "array",
							"description": "Related event IDs for the action. Use only IDs from allowed_event_ids. Return [] when none exist. Never return hypothesis IDs, action IDs, placeholders, or invented identifiers.",
							"items": map[string]any{
								"type": "string",
							},
						},
					},
					"required": []string{"id", "priority", "action", "reason", "related_ids"},
				},
			},
			"evidence_gaps": map[string]any{
				"type":        "array",
				"description": "Array of evidence gap objects. Never return a string or null.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{
							"type": "string",
						},
						"title": map[string]any{
							"type": "string",
						},
						"why": map[string]any{
							"type": "string",
						},
						"severity": map[string]any{
							"type":        "string",
							"enum":        []string{string(GapSeverityHigh), string(GapSeverityMedium), string(GapSeverityLow)},
							"description": "How important the evidence gap is.",
						},
					},
					"required": []string{"id", "title", "why", "severity"},
				},
			},
			"cited_event_ids": map[string]any{
				"type":        "array",
				"description": "Event IDs cited anywhere in the answer. Use only IDs from allowed_event_ids. Return [] when none exist. Never return hypothesis IDs, action IDs, placeholders, or invented identifiers.",
				"items": map[string]any{
					"type": "string",
				},
			},
		},
		"required": []string{"status", "summary", "confidence", "hypotheses", "recommended_actions", "evidence_gaps", "cited_event_ids"},
	}
}
