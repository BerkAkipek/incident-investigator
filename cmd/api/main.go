package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	appadviser "github.com/BerkAkipek/incident-investigator/internal/app/adviser"
	appevents "github.com/BerkAkipek/incident-investigator/internal/app/events"
	appinvestigations "github.com/BerkAkipek/incident-investigator/internal/app/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/database"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	apphttp "github.com/BerkAkipek/incident-investigator/internal/http"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool, err := database.NewPostgresPool(databaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer pool.Close()

	eventRepo := events.NewPostgresRepository(pool)
	investigationRepo := investigations.NewPostgresRepository(pool)
	eventService := appevents.NewService(eventRepo)
	investigationService := appinvestigations.NewService(investigationRepo, eventRepo)
	adviserService := appadviser.Service(appadviser.NewStubService())
	adviserHooks := adviserLoggingHooks{}

	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey != "" {
		options := []appadviser.GeminiOption{}
		if model := os.Getenv("GEMINI_MODEL"); model != "" {
			options = append(options, appadviser.WithGeminiModel(model))
		}
		if baseURL := os.Getenv("GEMINI_BASE_URL"); baseURL != "" {
			options = append(options, appadviser.WithGeminiBaseURL(baseURL))
		}

		provider, err := appadviser.NewGeminiProvider(geminiAPIKey, options...)
		if err != nil {
			log.Printf("gemini provider disabled: %v", err)
		} else {
			adviserService = appadviser.NewModelService(provider, adviserService, adviserHooks)
			log.Printf("gemini adviser enabled with model %q", modelNameFromEnv())
		}
	}

	router := apphttp.NewRouter(eventService, investigationService, adviserService)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("database connection established")
	log.Printf("incident investigator API listening on %s", server.Addr)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-signalCtx.Done()
	log.Println("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}

	log.Println("server stopped")
}

func modelNameFromEnv() string {
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		return "gemini-2.5-flash"
	}
	return model
}

type adviserLoggingHooks struct{}

func (adviserLoggingHooks) OnPromptBuilt(prompt appadviser.Prompt) {
	payloadSize := len(prompt.System) + len(prompt.User)
	log.Printf("adviser prompt built: system_chars=%d user_chars=%d total_chars=%d", len(prompt.System), len(prompt.User), payloadSize)
}

func (adviserLoggingHooks) OnProviderSuccess(duration time.Duration) {
	log.Printf("adviser provider success: duration=%s", duration.Round(time.Millisecond))
}

func (adviserLoggingHooks) OnProviderError(duration time.Duration, err error) {
	log.Printf("adviser provider error: duration=%s err=%v", duration.Round(time.Millisecond), err)
}

func (adviserLoggingHooks) OnValidationError(err error) {
	log.Printf("adviser validation error: %v", err)
}

func (adviserLoggingHooks) OnFallback(reason string) {
	log.Printf("adviser fallback triggered: reason=%s", reason)
}

func (adviserLoggingHooks) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct{}{})
}
