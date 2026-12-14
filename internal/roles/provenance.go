package roles

import (
	"context"
	"strings"

	"github.com/BaaRai/airtex/internal/db"
)

// computeProvenance decides a fact's provenance SERVER-SIDE (ARTEX
// record_fact learning): every evidence line must appear verbatim in a
// recorded tool_result of the work item that produced the fact. Output the
// agent actually produced is "recorded"; anything else is "unverified" and
// can never prove a goal. The agent never sets provenance itself.
func computeProvenance(ctx context.Context, d *db.DB, taskID, workID int64, evidenceLines []string) (string, int) {
	if len(evidenceLines) == 0 {
		return "unverified", 0
	}
	// Prefer the work item's own tool results; fall back to the whole task
	// (a fact may cite output recorded while an earlier work item ran).
	corpus, err := d.ListToolResults(ctx, taskID, workID, 500)
	if err != nil || len(corpus) == 0 {
		corpus, err = d.ListToolResultsAll(ctx, taskID, 500)
		if err != nil {
			return "unverified", 0
		}
	}
	verified := 0
	for _, line := range evidenceLines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, a := range corpus {
			if strings.Contains(a.Detail, line) {
				verified++
				break
			}
		}
	}
	if verified == len(nonEmpty(evidenceLines)) && verified > 0 {
		return "recorded", verified
	}
	return "unverified", verified
}

func nonEmpty(lines []string) []string {
	var out []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}
