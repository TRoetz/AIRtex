package roles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Autumn-27/norma/tool"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/playbook"
)

// SolutionsDir is the workspace convention folder where workers deliver
// solution documentation: playbook-template artefacts (design documents,
// ADRs, runbooks) live here, delivered as artifact nodes and proven with
// record_evidence.
const SolutionsDir = "docs/solutions"

const solutionsReadme = `# Solution documentation

Delivered solution documents for this task, produced from the AIRtex
engineering playbook (` + "`playbook`" + ` tool: action=template, Volume 8 documentation
standards).

Conventions:
- One document per delivered solution or concern; kebab-case file names.
- Use the mandated template when one exists (ADR, design document, risk
  assessment, runbook, ...). A deliverable that ignores its template is
  incomplete.
- Cite governing standards inside documents as "Volume N §X — Title",
  referencing sections actually read via the playbook tool.
- Never invent values for [SET]-style placeholders; record them as facts.
- Deliver each document with deliver_solution, then bind evidence with
  record_evidence (kind=command, e.g. ` + "`cat <file>`" + `) so the delivery is
  server-verified.
`

// EnsureSolutionsDir creates <workspace>/docs/solutions with the conventions
// README when missing. Idempotent; called at worker start so the delivery
// folder always exists before a run.
func EnsureSolutionsDir(workspace string) error {
	dir := filepath.Join(workspace, SolutionsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", SolutionsDir, err)
	}
	readme := filepath.Join(dir, "README.md")
	if _, err := os.Stat(readme); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.WriteFile(readme, []byte(solutionsReadme), 0o644)
}

// playbookTool serves the embedded engineering playbook library to agent
// sessions: standards navigation, verbatim section retrieval, and the
// mandated template pack. Output is recorded tool output, so standards
// cited in facts/evidence are server-reverifiable.
func playbookTool() tool.CoreTool {
	return tool.Build(tool.Spec{
		Name: "playbook",
		Description: "The engineering playbook: 16 volumes of engineering standards + mandated artefact " +
			"templates (ADR, design documents, risk assessments, runbooks...). Actions: " +
			"catalog (volume map), list (group: files + sections), search (query), " +
			"read (path: whole file), section (path + number e.g. \"6.6\"), template (name). " +
			"Cite standards as \"Volume N §X — Title\" — only sections you actually read here; " +
			"output is recorded tool output the server re-verifies against.",
		Schema: obj(map[string]any{
			"action": str("catalog|list|search|read|section|template"),
			"query":  str("search terms (action=search)"),
			"path":   str("playbook file path or basename (action=read|section)"),
			"group":  str("group name filter, e.g. \"Volume 7\" (action=list)"),
			"number": str("section number, e.g. \"1.2\" (action=section)"),
			"name":   str("template name or basename (action=template)"),
			"limit":  integer("max search results (action=search)"),
		}, "action"),
		ReadOnly:   alwaysTrue,
		Concurrent: alwaysTrue,
		Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
			var args struct {
				Action string `json:"action"`
				Query  string `json:"query"`
				Path   string `json:"path"`
				Group  string `json:"group"`
				Number string `json:"number"`
				Name   string `json:"name"`
				Limit  int    `json:"limit"`
			}
			if err := decode(in, &args); err != nil {
				return toolErrf("%v", err), nil
			}
			lib, err := playbook.Default()
			if err != nil {
				return toolErrf("playbook unavailable: %v", err), nil
			}
			switch args.Action {
			case "catalog":
				return tool.Text(lib.Catalog()), nil
			case "list":
				groups := lib.ListGroup(args.Group)
				if len(groups) == 0 {
					return toolErrf("no group matches %q (action=catalog lists groups)", args.Group), nil
				}
				return jsonText(groups), nil
			case "search":
				if strings.TrimSpace(args.Query) == "" {
					return toolErrf("query is required"), nil
				}
				hits := lib.Search(args.Query, args.Limit)
				if len(hits) == 0 {
					return tool.Text("no matches — try fewer/broader terms, or action=list to browse"), nil
				}
				return jsonText(hits), nil
			case "read":
				out, err := lib.Read(args.Path, 0)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return tool.Text(out), nil
			case "section":
				out, err := lib.Section(args.Path, args.Number)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return tool.Text(out), nil
			case "template":
				out, err := lib.Template(args.Name)
				if err != nil {
					return toolErrf("%v", err), nil
				}
				return tool.Text(out), nil
			default:
				return toolErrf("action must be catalog|list|search|read|section|template"), nil
			}
		},
	})
}

// maxDeliverBytes caps what deliver_solution accepts and echoes.
const maxDeliverBytes = 1 << 20 // 1 MiB

// deliverSolutionTool turns a written solution document into a delivered
// artifact: the file is verified inside the workspace, recorded as an
// artifact node (yields edge from the work item), and its outline + head are
// echoed — recorded tool output the worker can quote verbatim into
// record_evidence, closing the proof chain for the delivery.
func (w *Worker) deliverSolutionTool() tool.CoreTool {
	d := w.DB
	taskID, workID := w.TaskID, w.Work.ID
	ws := w.Workspace
	return tool.Build(tool.Spec{
		Name: "deliver_solution",
		Description: "Deliver a solution document from the workspace: verifies the file exists inside the " +
			"workspace, records it as an artifact node bound to your work item, and echoes its outline " +
			"and head. Solution documents live in " + SolutionsDir + "/ and follow playbook templates. " +
			"After delivering, bind proof with record_evidence(node_id=<artifact_id>, kind=\"command\") " +
			"quoting output you actually ran (e.g. cat <path>).",
		Schema: obj(map[string]any{
			"path":    str("workspace-relative path, e.g. docs/solutions/health-endpoint-design.md"),
			"title":   str("document title"),
			"summary": str("one-paragraph summary of the delivered solution"),
		}, "path", "title"),
		ReadOnly:   alwaysFalse,
		Concurrent: alwaysTrue,
		Run: func(ctx context.Context, in json.RawMessage, tc *tool.ToolContext) (tool.Result, error) {
			var args struct {
				Path    string `json:"path"`
				Title   string `json:"title"`
				Summary string `json:"summary"`
			}
			if err := decode(in, &args); err != nil {
				return toolErrf("%v", err), nil
			}
			rel := strings.TrimSpace(strings.ReplaceAll(args.Path, "\\", "/"))
			abs := rel
			if !filepath.IsAbs(abs) {
				abs = filepath.Join(ws, rel)
			}
			if !pathWithin(ws, filepath.Clean(abs)) {
				return toolErrf("REFUSED: %s is outside the workspace", args.Path), nil
			}
			st, err := os.Stat(abs)
			if err != nil || st.IsDir() {
				return toolErrf("file not found: %s — write the document first (Write tool)", args.Path), nil
			}
			if st.Size() > maxDeliverBytes {
				return toolErrf("REFUSED: %s is %d bytes (> %d KiB) — deliver documents, not binaries",
					args.Path, st.Size(), maxDeliverBytes/1024), nil
			}
			data, err := os.ReadFile(abs)
			if err != nil {
				return toolErrf("%v", err), nil
			}
			body := args.Summary
			if body != "" {
				body += "\n\n"
			}
			body += fmt.Sprintf("Path: %s\n\n%s", rel, clampForNode(string(data), 4096))
			payload, _ := json.Marshal(map[string]any{"path": rel, "bytes": st.Size()})
			node, err := d.AddNode(ctx, taskID, db.KindArtifact, args.Title, body,
				db.NodeOpts{Payload: string(payload)})
			if err != nil {
				return toolErrf("%v", err), nil
			}
			d.AddEdge(ctx, taskID, workID, node.ID, "yields")
			return jsonText(map[string]any{
				"ok":          true,
				"artifact_id": node.ID,
				"path":        rel,
				"bytes":       st.Size(),
				"outline":     docOutline(string(data), 40),
				"head":        clampForNode(string(data), 2048),
				"next": fmt.Sprintf(
					"record_evidence(node_id=%d, kind=\"command\", command=..., exit_code=0, excerpt=...) "+
						"quoting output you actually ran (e.g. cat %s), or quote the head above verbatim.",
					node.ID, rel),
			}), nil
		},
	})
}

// clampForNode truncates document text for node bodies / tool echoes.
func clampForNode(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n\n[... truncated]"
}

var docHeadingRe = regexp.MustCompile(`^#{1,4}\s+(.+?)\s*#*$`)

// docOutline extracts up to max headings from a markdown document for the
// deliver_solution echo (fence-aware: # lines inside code blocks are not
// headings).
func docOutline(s string, max int) []string {
	var out []string
	fence := false
	for _, ln := range strings.Split(s, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		if m := docHeadingRe.FindStringSubmatch(ln); m != nil {
			out = append(out, m[1])
			if len(out) >= max {
				break
			}
		}
	}
	if out == nil {
		out = []string{"(no headings)"}
	}
	return out
}
