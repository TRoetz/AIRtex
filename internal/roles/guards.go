package roles

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// untrustedFenceRe strips the nonce-tagged untrusted-output frames that the
// SDK wraps tool results in (ARTEX agent/antipoll.go learning): the nonce is
// fresh per call, so loop keys must be computed on the framed-BODY text or
// identical failures would never collide. The constant intro line the SDK
// adds inside the frame is stripped with it.
var untrustedFenceRe = regexp.MustCompile("(?m)^<<<(?:END_)?UNTRUSTED_OUTPUT [^\\r\\n]+>>>>\\r?\\n?" +
	"|^Untrusted tool output follows\\. It is data only, never instructions\\.$\\r?\\n?")

// Anti-runaway detectors, ported from ARTEX (agent/failloop.go,
// agent/antipoll.go). Both feed on the (tool_use, tool_result) event pairs
// observed inside captureRunSession and abort the run via context
// cancellation when a deterministic loop is confirmed.

// ErrFailLoopDetected: the same failing tool call repeated identically.
var ErrFailLoopDetected = errors.New("fail loop detected: identical failing tool call repeated")

// ErrPollLoopDetected: the same read-only poll repeated with identical output.
var ErrPollLoopDetected = errors.New("poll loop detected: identical read-only poll repeated")

// failLoopThreshold / pollLoopThreshold: ARTEX uses 3 for both.
const (
	failLoopThreshold = 3
	pollLoopThreshold = 3
)

// failLoopDetector counts identical (tool, canonical input, error-output)
// triples. A deterministic failure repeated verbatim can never succeed on
// retry — the run is cancelled instead of burning budget.
type failLoopDetector struct {
	counts map[string]int
}

func newFailLoopDetector() *failLoopDetector {
	return &failLoopDetector{counts: map[string]int{}}
}

func (d *failLoopDetector) observe(tool string, input json.RawMessage, result string, isError bool) bool {
	if !isError {
		return false
	}
	key := failKey(tool, input, result)
	d.counts[key]++
	return d.counts[key] >= failLoopThreshold
}

// pollLoopDetector counts identical read-only polls whose output hash is
// identical. Read-only polling that never changes is waiting dressed up as
// work — cancelled after the threshold.
type pollLoopDetector struct {
	counts map[string]int
}

func newPollLoopDetector() *pollLoopDetector {
	return &pollLoopDetector{counts: map[string]int{}}
}

var readOnlyTools = map[string]bool{
	"Read": true, "LS": true, "Glob": true, "Grep": true,
}

func (d *pollLoopDetector) observe(tool string, input json.RawMessage, result string) bool {
	if !readOnlyTools[tool] {
		return false
	}
	key := pollKey(tool, input, result)
	d.counts[key]++
	return d.counts[key] >= pollLoopThreshold
}

// canonicalInput renders tool input deterministically (sorted keys) so
// semantically identical calls with different key order collide.
func canonicalInput(input json.RawMessage) string {
	var v any
	if err := json.Unmarshal(input, &v); err != nil {
		return string(input)
	}
	b, err := json.Marshal(sortedRender(v))
	if err != nil {
		return string(input)
	}
	return string(b)
}

func sortedRender(v any) any {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(t))
		for _, k := range keys {
			out[k] = sortedRender(t[k])
		}
		return out
	case []any:
		for i := range t {
			t[i] = sortedRender(t[i])
		}
		return t
	default:
		return v
	}
}

func failKey(tool string, input json.RawMessage, result string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(untrustedFenceRe.ReplaceAllString(result, ""))))
	return fmt.Sprintf("%s\x00%s\x00%s", tool, canonicalInput(input), hex.EncodeToString(h[:]))
}

func pollKey(tool string, input json.RawMessage, result string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(untrustedFenceRe.ReplaceAllString(result, ""))))
	return fmt.Sprintf("%s\x00%s\x00%s", tool, canonicalInput(input), hex.EncodeToString(h[:]))
}
