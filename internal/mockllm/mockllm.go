// Package mockllm is a scripted llm.Provider for deterministic tests: it
// replays canned model turns (text + tool calls) through Norma's streaming
// protocol, so the whole engine can be exercised end-to-end without a network.
package mockllm

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"strings"
	"sync"

	"github.com/Autumn-27/norma/llm"
)

// ToolCall is one scripted tool invocation.
type ToolCall struct {
	ID    string
	Name  string
	Input any // marshaled to JSON as the tool input
}

// Turn is one scripted model turn. Non-empty ToolCalls end the turn with
// stop_reason "tool_use" (the harness executes them and calls again); text
// only ends with the model stopping (ReasonCompleted).
type Turn struct {
	Text      string
	ToolCalls []ToolCall
}

// Script is a provider that replays turns in order. Stream pops one turn per
// call; exhausting the script yields an error (a test that over-runs its
// script fails loudly instead of hanging).
type Script struct {
	mu    sync.Mutex
	turns []Turn
	pos   int

	// Calls records every CompletionRequest received, for assertions.
	Calls []llm.CompletionRequest
}

// New builds a script provider.
func New(turns ...Turn) *Script { return &Script{turns: turns} }

// Turns returns how many turns were scripted.
func (s *Script) Turns() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.turns)
}

// Consumed returns how many turns have been replayed.
func (s *Script) Consumed() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pos
}

func (s *Script) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	s.mu.Lock()
	s.Calls = append(s.Calls, req)
	var turn Turn
	if s.pos >= len(s.turns) {
		s.mu.Unlock()
		return func(yield func(llm.StreamEvent, error) bool) {
			yield(llm.StreamEvent{}, fmt.Errorf("mockllm: script exhausted after %d turns", s.pos))
		}
	}
	turn = s.turns[s.pos]
	s.pos++
	s.mu.Unlock()

	return func(yield func(llm.StreamEvent, error) bool) {
		yield(llm.StreamEvent{Type: llm.SEMessageStart}, nil)
		if turn.Text != "" {
			yield(llm.StreamEvent{Type: llm.SETextDelta, Text: turn.Text}, nil)
		}
		for i, tc := range turn.ToolCalls {
			raw, err := json.Marshal(tc.Input)
			if err != nil {
				yield(llm.StreamEvent{}, err)
				return
			}
			id := tc.ID
			if id == "" {
				id = fmt.Sprintf("call_%d_%d", s.pos, i)
			}
			yield(llm.StreamEvent{
				Type:     llm.SEToolUseStart,
				ToolID:   id,
				ToolName: tc.Name,
			}, nil)
			yield(llm.StreamEvent{Type: llm.SEToolInputJSON, Text: string(raw)}, nil)
		}
		stop := "end_turn"
		if len(turn.ToolCalls) > 0 {
			stop = "tool_use"
		}
		yield(llm.StreamEvent{
			Type:       llm.SEMessageDelta,
			StopReason: stop,
			Usage:      llm.Usage{InputTokens: 10, OutputTokens: 5},
		}, nil)
		yield(llm.StreamEvent{Type: llm.SEMessageStop}, nil)
	}
}

// Complete answers with the next scripted turn's text (used by compaction
// and any non-streaming path).
func (s *Script) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Calls = append(s.Calls, req)
	if s.pos >= len(s.turns) {
		return llm.Message{}, "", llm.Usage{}, fmt.Errorf("mockllm: script exhausted")
	}
	turn := s.turns[s.pos]
	s.pos++
	msg := llm.Message{Role: llm.RoleAssistant}
	if turn.Text != "" {
		msg.Content = append(msg.Content, llm.ContentBlock{Type: llm.BlockText, Text: turn.Text})
	}
	for _, tc := range turn.ToolCalls {
		raw, err := json.Marshal(tc.Input)
		if err != nil {
			return llm.Message{}, "", llm.Usage{}, err
		}
		msg.Content = append(msg.Content, llm.ContentBlock{
			Type:  llm.BlockToolUse,
			ID:    tc.ID,
			Name:  tc.Name,
			Input: raw,
		})
	}
	stop := "end_turn"
	if len(turn.ToolCalls) > 0 {
		stop = "tool_use"
	}
	return msg, stop, llm.Usage{InputTokens: 10, OutputTokens: 5}, nil
}

// Routed is a provider that dispatches each request to a per-role Script by
// matching a marker substring in the request's system prompt (planner vs
// worker sessions run concurrently; one sequential script cannot serve both).
type Routed struct {
	mu     sync.Mutex
	routes []route
}

type route struct {
	marker string
	script *Script
}

// Route registers a script for requests whose system prompt contains marker.
func (r *Routed) Route(marker string, script *Script) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes = append(r.routes, route{marker: marker, script: script})
}

func (r *Routed) pick(req llm.CompletionRequest) (*Script, error) {
	sys := strings.Join(req.System, "\n")
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rt := range r.routes {
		if strings.Contains(sys, rt.marker) {
			return rt.script, nil
		}
	}
	return nil, fmt.Errorf("mockllm: no route for system prompt (markers missing)")
}

// Stream implements llm.Provider.
func (r *Routed) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	s, err := r.pick(req)
	if err != nil {
		return func(yield func(llm.StreamEvent, error) bool) { yield(llm.StreamEvent{}, err) }
	}
	return s.Stream(ctx, req)
}

// Complete implements llm.Provider.
func (r *Routed) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
	s, err := r.pick(req)
	if err != nil {
		return llm.Message{}, "", llm.Usage{}, err
	}
	return s.Complete(ctx, req)
}
