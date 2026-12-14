package loop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Autumn-27/norma/llm"
)

// ErrGoalDecompositionContract: the decomposition run did not honor the
// strict JSON tool-free contract after one retry (ARTEX
// ErrGoalDecompositionContract learning: a task whose goals cannot be
// structured fails loudly instead of running on guesswork).
var ErrGoalDecompositionContract = errors.New("goal decomposition contract violated")

// GoalSpec is one decomposed goal.
type GoalSpec struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

const decomposePrompt = `You decompose a software-development goal into independent, verifiable GOALS
(not tasks). Reply with ONLY a JSON object, no prose, no code fences:

{"goals": [{"title": "<short imperative>", "body": "<what done looks like, verifiable>"}]}

Rules: 1-8 goals. Each goal is a user-visible capability or quality bar,
provable by tests or inspection. No implementation steps, no work items.`

// DecomposeGoals runs the strict-contract decomposition: one attempt, one
// retry, then ErrGoalDecompositionContract.
func DecomposeGoals(ctx context.Context, p llm.Provider, model string, goalText string) ([]GoalSpec, error) {
	var lastErr error
	for attempt := range 2 {
		specs, err := decomposeOnce(ctx, p, goalText)
		if err == nil {
			return specs, nil
		}
		lastErr = err
		_ = attempt
	}
	return nil, fmt.Errorf("%w: %v", ErrGoalDecompositionContract, lastErr)
}

func decomposeOnce(ctx context.Context, p llm.Provider, goalText string) ([]GoalSpec, error) {
	req := llm.CompletionRequest{
		System:    []string{decomposePrompt},
		Messages:  []llm.Message{llm.UserText("Goal: " + goalText)},
		MaxTokens: 2000,
	}
	msg, _, _, err := p.Complete(ctx, req)
	if err != nil {
		return nil, err
	}
	text := msg.Text()
	// Tolerate stray fences but nothing else: the contract is JSON-only.
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)
	var out struct {
		Goals []GoalSpec `json:"goals"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return nil, fmt.Errorf("not the contract JSON: %w", err)
	}
	if len(out.Goals) == 0 || len(out.Goals) > 8 {
		return nil, fmt.Errorf("contract wants 1-8 goals, got %d", len(out.Goals))
	}
	for i, g := range out.Goals {
		if strings.TrimSpace(g.Title) == "" {
			return nil, fmt.Errorf("goal %d has empty title", i)
		}
	}
	return out.Goals, nil
}
