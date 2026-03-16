package adviser

import (
	"context"
	"encoding/json"
	"time"
)

type PromptProvider interface {
	Generate(ctx context.Context, prompt Prompt) (string, error)
}

type ModelService struct {
	provider PromptProvider
	fallback Service
	hooks    ProviderHooks
}

type ProviderHooks interface {
	OnPromptBuilt(prompt Prompt)
	OnProviderSuccess(duration time.Duration)
	OnProviderError(duration time.Duration, err error)
	OnValidationError(err error)
	OnFallback(reason string)
}

type NoopProviderHooks struct{}

func (NoopProviderHooks) OnPromptBuilt(Prompt)                 {}
func (NoopProviderHooks) OnProviderSuccess(time.Duration)      {}
func (NoopProviderHooks) OnProviderError(time.Duration, error) {}
func (NoopProviderHooks) OnValidationError(error)              {}
func (NoopProviderHooks) OnFallback(string)                    {}

func NewModelService(provider PromptProvider, fallback Service, hooks ...ProviderHooks) *ModelService {
	if fallback == nil {
		fallback = NewStubService()
	}
	instrumentation := ProviderHooks(NoopProviderHooks{})
	if len(hooks) > 0 && hooks[0] != nil {
		instrumentation = hooks[0]
	}
	return &ModelService{
		provider: provider,
		fallback: fallback,
		hooks:    instrumentation,
	}
}

func (s *ModelService) Respond(ctx context.Context, request ChatRequest) (ChatResponse, error) {
	if s.provider == nil {
		s.hooks.OnFallback("provider_missing")
		return s.fallback.Respond(ctx, request)
	}

	prompt, err := BuildPrompt(PromptInput{Request: request})
	if err != nil {
		return ChatResponse{}, err
	}
	s.hooks.OnPromptBuilt(prompt)

	start := time.Now()
	raw, err := s.provider.Generate(ctx, prompt)
	if err != nil {
		s.hooks.OnProviderError(time.Since(start), err)
		s.hooks.OnFallback("provider_error")
		return s.fallback.Respond(ctx, request)
	}
	s.hooks.OnProviderSuccess(time.Since(start))

	var response ChatResponse
	if err := json.Unmarshal([]byte(raw), &response); err != nil {
		s.hooks.OnValidationError(err)
		s.hooks.OnFallback("invalid_json")
		return s.fallback.Respond(ctx, request)
	}
	if err := ValidateChatResponse(response, request); err != nil {
		s.hooks.OnValidationError(err)
		s.hooks.OnFallback("validation_error")
		return s.fallback.Respond(ctx, request)
	}

	return response, nil
}
