package llmruntime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"bootstrap/internal/common/config"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
)

var ErrMissingAPIKey = errors.New("llm google genai api key is required")
var ErrPromptNotFound = errors.New("llm prompt not found")
var ErrNotInitialized = errors.New("llm runtime is not initialized")

type Runtime struct {
	genkit    *genkit.Genkit
	modelName string
}

func New(ctx context.Context) (*Runtime, error) {
	settings := config.Settings
	apiKey := settings.Services.GoogleGenaiAPIKey
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	googleAI := &googlegenai.GoogleAI{
		APIKey: apiKey,
	}

	instance := genkit.Init(ctx, genkit.WithPlugins(googleAI))
	if instance == nil {
		return nil, ErrNotInitialized
	}

	if promptDir := findPromptDir([]string{"./prompts"}); promptDir != "" {
		genkit.LoadPromptDir(instance, promptDir, "llm")
	}

	return &Runtime{
		genkit:    instance,
		modelName: settings.LLM.SmallModelName,
	}, nil
}

func (r *Runtime) Generate(ctx context.Context, promptName string, input map[string]any) (string, error) {
	if r == nil || r.genkit == nil {
		return "", ErrNotInitialized
	}

	prompt := genkit.LookupPrompt(r.genkit, promptName)
	if prompt == nil {
		return "", fmt.Errorf("%w: %s", ErrPromptNotFound, promptName)
	}

	genOpts, err := prompt.Render(ctx, input)
	if err != nil {
		return "", fmt.Errorf("rendering prompt: %w", err)
	}

	genOpts.Model = r.modelName

	response, err := genkit.GenerateWithRequest(ctx, r.genkit, genOpts, nil, nil)
	if err != nil {
		return "", fmt.Errorf("generating llm output: %w", err)
	}

	text := response.Text()
	if text == "" && response.Message != nil && len(response.Message.Content) > 0 {
		text = response.Message.Content[0].Text
	}
	text = strings.TrimSpace(text)

	if text == "" {
		return "", fmt.Errorf("llm response is empty")
	}

	return text, nil
}

func findPromptDir(possiblePaths []string) string {
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return ""
}
