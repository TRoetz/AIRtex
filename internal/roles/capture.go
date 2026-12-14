package roles

import (
	"context"
	"strings"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"

	"github.com/BaaRai/airtex/internal/db"
)

// ActivityRecorder appends one audit row and returns its id.
type ActivityRecorder func(db.Activity) (int64, error)

// captureRunSession ranges over a session's event stream and does the three
// jobs ARTEX's capture layer does (docs/AGENT-LOOP.md §6.2):
//
//  1. guards — feed the fail-loop and poll-loop detectors from
//     tool_use/tool_result pairs; a confirmed loop cancels the run via
//     context.WithCancelCause;
//  2. audit trail — every event becomes an activity row (the DB is the
//     source of truth that provenance and evidence checks verify against);
//  3. terminal reporting — final text + harness terminal reason.
func captureRunSession(
	ctx context.Context,
	s *agentcore.Session,
	input string,
	role string,
	taskID, nodeID int64,
	record ActivityRecorder,
) (string, harness.TerminalReason, error) {
	return captureRunSessionMsg(ctx, s, llm.UserText(input), role, taskID, nodeID, record)
}

// captureRunSessionMsg is captureRunSession for a pre-built user message —
// multimodal callers (task attachments as image blocks) use this.
func captureRunSessionMsg(
	ctx context.Context,
	s *agentcore.Session,
	input llm.Message,
	role string,
	taskID, nodeID int64,
	record ActivityRecorder,
) (string, harness.TerminalReason, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	failDet := newFailLoopDetector()
	pollDet := newPollLoopDetector()

	toolNames := map[string]string{}  // tool_use id -> tool name
	toolInputs := map[string]string{} // tool_use id -> raw input JSON
	var textBuf strings.Builder

	flushText := func() {
		t := strings.TrimSpace(textBuf.String())
		textBuf.Reset()
		if t == "" || record == nil {
			return
		}
		record(db.Activity{
			TaskID: taskID, NodeID: nodeID, Session: s.SessionID(), Role: role,
			Kind: "text", Summary: firstLine(t, 200), Detail: t,
		})
	}

	var reason harness.TerminalReason
	var finalText string

	for ev, err := range s.PromptMsg(ctx, input) {
		if err != nil {
			flushText()
			return finalText, reason, err
		}
		switch ev.Kind {
		case harness.KindText:
			textBuf.WriteString(ev.Text)
		case harness.KindThinking:
			// Reasoning deltas are not recorded: token-heavy, low signal, and
			// the audit trail's job is tool provenance.
		case harness.KindToolUse:
			flushText()
			if ev.ToolUse != nil {
				toolNames[ev.ToolUse.ID] = ev.ToolUse.Name
				toolInputs[ev.ToolUse.ID] = string(ev.ToolUse.Input)
				if record != nil {
					record(db.Activity{
						TaskID: taskID, NodeID: nodeID, Session: s.SessionID(), Role: role,
						Kind: "tool_use", Tool: ev.ToolUse.Name,
						Summary: firstLine(string(ev.ToolUse.Input), 200),
						Detail:  string(ev.ToolUse.Input),
					})
				}
			}
		case harness.KindToolResult:
			if ev.ToolResult == nil {
				continue
			}
			name := toolNames[ev.ToolResult.ToolUseID]
			in := toolInputs[ev.ToolResult.ToolUseID]
			out := flattenBlocks(ev.ToolResult.Content)
			isErr := ev.ToolResult.IsError
			if record != nil {
				record(db.Activity{
					TaskID: taskID, NodeID: nodeID, Session: s.SessionID(), Role: role,
					Kind: "tool_result", Tool: name,
					Summary: firstLine(out, 200), Detail: out, IsError: isErr,
				})
			}
			// Guards: deterministic loops abort the run (ARTEX failloop /
			// antipoll learning). Cancellation propagates through the session.
			if failDet.observe(name, jsonRaw(in), out, isErr) {
				cancel(ErrFailLoopDetected)
			}
			if pollDet.observe(name, jsonRaw(in), out) {
				cancel(ErrPollLoopDetected)
			}
		case harness.KindResult:
			flushText()
			if ev.Terminal != nil {
				reason = ev.Terminal.Reason
				finalText = ev.Terminal.Text
			}
		}
	}
	if reason == "" {
		reason = harness.ReasonCompleted
	}
	if cause := context.Cause(ctx); cause != nil {
		return finalText, reason, cause
	}
	return finalText, reason, nil
}

func jsonRaw(s string) []byte {
	if s == "" {
		return []byte("{}")
	}
	return []byte(s)
}

// flattenBlocks renders tool-result content blocks to text.
func flattenBlocks(blocks []llm.ContentBlock) string {
	var b strings.Builder
	for _, blk := range blocks {
		switch blk.Type {
		case llm.BlockText:
			b.WriteString(blk.Text)
			b.WriteString("\n")
		case llm.BlockToolResult:
			b.WriteString(flattenBlocks(blk.Content))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func firstLine(s string, n int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > n {
		s = s[:n]
	}
	return s
}
