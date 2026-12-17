package loop

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Autumn-27/norma/llm"

	"github.com/BaaRai/airtex/internal/db"
)

// ResolveProvider builds the LLM provider for agent sessions: stored settings
// (the UI's settings area) win, environment variables fill the gaps
// (AIRTEX_FORMAT / AIRTEX_MODEL / AIRTEX_BASE_URL, plus Norma's standard
// API-key env fallback when no key is stored). An empty API key leaves the
// env fallback in charge.
func ResolveProvider(ctx context.Context, d *db.DB) (llm.Provider, error) {
	vals := map[string]string{}
	for _, key := range []string{
		db.SettingLLMFormat, db.SettingLLMModel, db.SettingLLMBaseURL, db.SettingLLMAPIKey,
	} {
		v, err := d.GetSetting(ctx, key)
		if err != nil {
			return nil, err
		}
		vals[key] = v
	}

	format := llm.Format(strings.ToLower(orSetting(vals[db.SettingLLMFormat], "AIRTEX_FORMAT", "anthropic")))
	switch format {
	case llm.FormatAnthropic, llm.FormatOpenAI, llm.FormatOpenAIResponses:
	default:
		return nil, fmt.Errorf("LLM format must be anthropic|openai|openai-responses (got %q)", format)
	}

	return llm.NewProvider(llm.Config{
		Format:  format,
		Model:   orSetting(vals[db.SettingLLMModel], "AIRTEX_MODEL", ""),
		BaseURL: orSetting(vals[db.SettingLLMBaseURL], "AIRTEX_BASE_URL", ""),
		APIKey:  vals[db.SettingLLMAPIKey],
	})
}

// orSetting prefers the stored setting, then the environment variable.
func orSetting(setting, envKey, def string) string {
	if setting != "" {
		return setting
	}
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return def
}
