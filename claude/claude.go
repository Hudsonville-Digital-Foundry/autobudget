// Package claude is a small client for Anthropic's Claude Messages API, for a household that adds
// its own API key. It goes through Laravel's HTTP client, so tests fake Claude with httpclienttest.
package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/httpclient"

	"autobudget/netguard"
)

const (
	MessagesURL  = "https://api.anthropic.com/v1/messages"
	ModelsURL    = "https://api.anthropic.com/v1/models?limit=1"
	apiVersion   = "2026-10-21"
	fallbackBeta = "server-side-fallback-2026-07-01"
	DefaultModel = "claude-haiku-5-5"
)

// Models are the ones a household can pick, the default first: Haiku keeps the cost low, which
// matters more here than depth, since a person checks every suggestion.
var Models = []string{DefaultModel, "claude-sonnet-5-5", "claude-opus-5-5"}

// fallbackModels accept fallbacks "default", which reruns a declined request on a model the API
// picks instead of failing.
var fallbackModels = []string{"claude-opus-5-5", "claude-sonnet-5-5"}

// ErrKey is a key Anthropic doesn't accept.
var ErrKey = errors.New("the key is wrong or was revoked")

// Request is one question that Claude answers as JSON matching Schema.
type Request struct {
	Key    string
	Model  string
	System string
	Prompt string
	Schema map[string]any
}

// Usage is what one answer cost, in tokens and in millionths of a US dollar.
type Usage struct {
	Model            string
	InputTokens      int
	CacheWriteTokens int
	CacheReadTokens  int
	OutputTokens     int
	CostMicros       int64
}

type response struct {
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

// Ask sends one question and decodes the JSON answer into out. Usage is filled in whenever Claude
// answered, even when the answer couldn't be used, since it was billed.
func Ask(ctx context.Context, request Request, out any) (Usage, error) {
	body := map[string]any{
		"model":      request.Model,
		"max_tokens": 16000,
		"system":     request.System,
		"messages":   []any{map[string]any{"role": "user", "content": request.Prompt}},
		"output_config": map[string]any{
			"effort": "low",
			"format": map[string]any{"type": "json_schema", "schema": request.Schema},
		},
		"cache_control": map[string]any{"type": "ephemeral"},
	}
	c := client(request.Key).Timeout(5 * time.Minute)
	if slices.Contains(fallbackModels, request.Model) {
		body["fallbacks"] = "default"
		c = c.Header("anthropic-beta", fallbackBeta)
	}

	res, err := c.JSON(body).Post(ctx, MessagesURL)
	if err != nil {
		return Usage{}, fmt.Errorf("couldn't reach the Claude API: %w", err)
	}
	if res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden {
		return Usage{}, ErrKey
	}
	if !res.Successful() {
		problem, _ := res.JSON[struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}]()
		return Usage{}, fmt.Errorf("the Claude API answered %d: %s", res.Status, cmpOr(problem.Error.Message, "no details"))
	}

	message, err := res.JSON[response]()
	if err != nil {
		return Usage{}, errors.New("the Claude API sent an answer Autobudget couldn't read")
	}
	served := cmpOr(message.Model, request.Model)
	u := message.Usage
	usage := Usage{
		Model: served, InputTokens: u.InputTokens, CacheWriteTokens: u.CacheCreationInputTokens,
		CacheReadTokens: u.CacheReadInputTokens, OutputTokens: u.OutputTokens,
		CostMicros: costMicros(served, u.InputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens, u.OutputTokens),
	}

	switch message.StopReason {
	case "refusal":
		return usage, errors.New("Claude declined to answer")
	case "max_tokens":
		return usage, errors.New("Claude's answer ran too long")
	}
	texts := []string{}
	for _, block := range message.Content {
		if block.Type == "text" {
			texts = append(texts, block.Text)
		}
	}
	if err := json.Unmarshal([]byte(strings.Join(texts, "")), out); err != nil {
		return usage, errors.New("Claude's answer wasn't the JSON Autobudget asked for")
	}

	return usage, nil
}

// CheckKey lists one model, which any working key may do and which costs nothing.
func CheckKey(ctx context.Context, key string) error {
	res, err := client(key).Timeout(15*time.Second).Get(ctx, ModelsURL)
	if err != nil {
		return fmt.Errorf("couldn't reach the Claude API: %w", err)
	}
	if res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden {
		return ErrKey
	}
	if !res.Successful() {
		return fmt.Errorf("the Claude API answered %d", res.Status)
	}

	return nil
}

func client(key string) *httpclient.Client {
	return httpclient.Transport(netguard.Shared()).Header("x-api-key", key).Header("anthropic-version", apiVersion)
}

// rates are US dollars per million tokens, which is also millionths of a dollar per token.
type rates struct{ input, cacheWrite, cacheRead, output float64 }

// prices are Anthropic's list prices for the models a household may pick and the ones a declined
// request falls back to, from platform.claude.com/docs/en/about-claude/pricing on 2026-12-10. Cache
// writes are the five-minute kind.
var prices = map[string]rates{
	"claude-haiku-5-5":  {0.10, 0.125, 0.01, 0.50},
	"claude-sonnet-5-5": {2, 2.50, 0.10, 10},
	"claude-sonnet-5":   {2, 2.50, 0.20, 10},
	"claude-opus-5-5":   {4, 5, 0.20, 20},
	"claude-opus-5":     {5, 6.25, 0.50, 25},
	"claude-fable-5-2":  {8, 10, 0.20, 40},
	"claude-fable-5-1":  {10, 12.50, 0.25, 50},
}

// haikuLong is Claude Haiku 5.5's price for a prompt over 100,000 tokens.
var haikuLong = rates{0.50, 0.625, 0.05, 2.50}

// costMicros prices a model the table doesn't list at the dearest rates in it, so the monthly limit
// errs toward stopping early.
func costMicros(model string, input, cacheWrite, cacheRead, output int) int64 {
	r, ok := prices[model]
	if !ok {
		r = prices["claude-fable-5-1"]
	}
	if model == "claude-haiku-5-5" && input+cacheWrite+cacheRead > 100_000 {
		r = haikuLong
	}

	return int64(math.Ceil(float64(input)*r.input + float64(cacheWrite)*r.cacheWrite + float64(cacheRead)*r.cacheRead + float64(output)*r.output))
}

func cmpOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
