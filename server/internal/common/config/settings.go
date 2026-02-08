package config

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

var devEnvs = []string{"local", "testing", "development"}

type AuthSettings struct {
	ClerkSecretKey      string `env:"CLERK_SECRET_KEY"`
	ClerkPublishableKey string `env:"CLERK_PUBLISHABLE_KEY"`
}

type DatastoreSettings struct {
	DatabaseURL string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@localhost:5432/bootstrap"`
}

type ServiceSettings struct {
	GoogleGenaiAPIKey string `env:"GOOGLE_GENAI_API_KEY"`
}

type LLMSettings struct {
	SmallModelName string `env:"SMALL_MODEL_NAME" envDefault:"gemini-3-flash-preview"`
	LargeModelName string `env:"LARGE_MODEL_NAME" envDefault:"gemini-3-pro-preview"`
}

type QueueSettings struct {
	Enabled     bool          `env:"ENABLED" envDefault:"true"`
	WorkerCount int           `env:"WORKER_COUNT" envDefault:"5"`
	JobTimeout  time.Duration `env:"JOB_TIMEOUT" envDefault:"30s"`
}

type SchedulerSettings struct {
	Enabled           bool          `env:"ENABLED" envDefault:"false"`
	HeartbeatInterval time.Duration `env:"HEARTBEAT_EVERY" envDefault:"30m"`
	TaskTimeout       time.Duration `env:"TASK_TIMEOUT" envDefault:"10s"`
}

type LifecycleSettings struct {
	WorkerShutdownTimeout time.Duration `env:"WORKER_SHUTDOWN_TIMEOUT" envDefault:"10s"`
	ApiShutdownTimeout    time.Duration `env:"API_SHUTDOWN_TIMEOUT" envDefault:"5s"`
}

type GlobalSettings struct {
	Environment string `env:"ENVIRONMENT" envDefault:"development"`
	ApiPort     string `env:"API_PORT" envDefault:"5000"`
	LogLevel    string `env:"LOG_LEVEL" envDefault:"info"`

	Auth       AuthSettings      `envPrefix:"AUTH__"`
	Datastores DatastoreSettings `envPrefix:"DATASTORES__"`
	Services   ServiceSettings   `envPrefix:"SERVICES__"`
	LLM        LLMSettings       `envPrefix:"LLM__"`
	Queue      QueueSettings     `envPrefix:"QUEUE__"`
	Scheduler  SchedulerSettings `envPrefix:"SCHEDULER__"`
	Lifecycle  LifecycleSettings `envPrefix:"LIFECYCLE__"`
}

var Settings GlobalSettings

func init() {
	_ = godotenv.Load()
	Settings = load()
}

func Load() GlobalSettings {
	return load()
}

func load() GlobalSettings {
	var cfg GlobalSettings
	if err := env.Parse(&cfg); err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse config: %v\n", err)
		os.Exit(1)
	}

	return cfg
}

func IsDevelopment() bool {
	return slices.Contains(devEnvs, Settings.Environment)
}
