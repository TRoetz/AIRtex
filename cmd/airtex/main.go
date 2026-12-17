// Command airtex runs the AIRtex autonomous development loop.
//
//	airtex run --goal "add rate limiting to the checkout API" --repo ./myrepo
//	airtex status
//	airtex show 1
//
// The LLM the agents use and the playbook opt-in live in the settings area
// (web UI / REST); environment variables (AIRTEX_FORMAT, AIRTEX_MODEL,
// AIRTEX_BASE_URL + Norma's API-key fallback) fill unset settings.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Autumn-27/norma/llm"

	"github.com/BaaRai/airtex/internal/db"
	"github.com/BaaRai/airtex/internal/loop"
	"github.com/BaaRai/airtex/internal/server"
)

func main() {
	log.SetFlags(log.Ltime)
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:])
	case "serve":
		err = cmdServe(os.Args[2:])
	case "status":
		err = cmdStatus(os.Args[2:])
	case "show":
		err = cmdShow(os.Args[2:])
	case "help", "-h", "--help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "airtex:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `airtex — agentic recursive agent loop for software development

commands:
  run     run one development goal to completion
  serve   run the HTTP API + web UI (for the Vite React frontend)
  status  list tasks and their state
  show    print a task's graph (goals, work, facts, evidence)

serve flags:
  --addr    listen address (default :8790)
  --db      store file (default airtex.db)
  --web     directory of built frontend assets (web/dist); empty = API only

run flags:
  --goal       the development goal (required)
  --repo       workspace root the agent may modify (default: .)
  --db         store file (default: airtex.db)
  --workers    concurrent workers (default 3)
  --decompose  split the goal into 1-8 goals first (strict LLM contract)
  --max-turns  task-wide tool-call budget (0 = unlimited)

environment (fallback for unset settings):
  AIRTEX_FORMAT  anthropic | openai | openai-responses (default anthropic)
  AIRTEX_MODEL   model name
  AIRTEX_BASE_URL custom endpoint
settings (web UI): LLM format/model/base URL/API key + playbook opt-in
`)
}

func dbFlag(fs *flag.FlagSet) *string { return fs.String("db", "airtex.db", "store file") }

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	goal := fs.String("goal", "", "development goal (required)")
	repo := fs.String("repo", ".", "workspace root")
	dbPath := dbFlag(fs)
	workers := fs.Int("workers", 3, "concurrent workers")
	decompose := fs.Bool("decompose", false, "decompose the goal first (strict contract)")
	maxTurns := fs.Int("max-turns", 0, "task-wide tool-call budget")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *goal == "" {
		return fmt.Errorf("--goal is required")
	}
	absRepo, err := loop.EnsureRepoDir(*repo)
	if err != nil {
		return err
	}

	d, err := db.Open(*dbPath)
	if err != nil {
		return err
	}
	defer d.Close()

	resolve := func(ctx context.Context) (llm.Provider, error) {
		return loop.ResolveProvider(ctx, d)
	}
	// Fail fast on an unusable provider; the engine re-resolves per session.
	if _, err := resolve(context.Background()); err != nil {
		return err
	}

	eng := loop.New(d, resolve, loop.Options{
		Workers:      *workers,
		TaskMaxTurns: *maxTurns,
	})
	eng.OnActivity = func(a db.Activity) {
		switch a.Kind {
		case "tool_use":
			fmt.Printf("  [%s] %s %s\n", roleTag(a.Role), a.Tool, firstN(a.Summary, 110))
		case "tool_result":
			MarkErr := ""
			if a.IsError {
				MarkErr = " (error)"
			}
			fmt.Printf("  [%s]   -> %s%s\n", roleTag(a.Role), firstN(a.Summary, 110), MarkErr)
		case "text":
			fmt.Printf("  [%s] %s\n", roleTag(a.Role), firstN(a.Detail, 200))
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var task *loop.Task
	if *decompose {
		task, err = eng.CreateTaskDecomposed(ctx, *goal, *goal, absRepo)
	} else {
		task, err = eng.CreateTask(ctx, *goal, *goal, absRepo)
	}
	if err != nil {
		return fmt.Errorf("start task: %w", err)
	}
	fmt.Printf("task #%d started (db=%s repo=%s)\n", task.ID(), *dbPath, absRepo)

	// Run to a terminal state (or interrupt).
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		row, err := d.GetTask(ctx, task.ID())
		if err != nil {
			return err
		}
		if db.IsTerminal(row.Status) {
			printSummary(ctx, d, task.ID())
			if row.Status != "done" {
				return fmt.Errorf("task ended with status %q", row.Status)
			}
			return nil
		}
		select {
		case <-ctx.Done():
			eng.StopAll()
			return fmt.Errorf("interrupted (task %d stays %q; rerun to resume)", task.ID(), row.Status)
		case <-ticker.C:
		}
	}
}

func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	dbPath := dbFlag(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := db.Open(*dbPath)
	if err != nil {
		return err
	}
	defer d.Close()
	tasks, err := d.ListTasks(context.Background())
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATUS\tPAUSED\tGOAL")
	for _, t := range tasks {
		goal := t.Goal
		if len(goal) > 60 {
			goal = goal[:57] + "..."
		}
		fmt.Fprintf(w, "%d\t%s\t%v\t%s\n", t.ID, t.Status, t.Paused, goal)
	}
	return w.Flush()
}

func cmdShow(args []string) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	dbPath := dbFlag(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: airtex show <task-id>")
	}
	var id int64
	if _, err := fmt.Sscanf(fs.Arg(0), "%d", &id); err != nil {
		return fmt.Errorf("bad id: %v", err)
	}
	d, err := db.Open(*dbPath)
	if err != nil {
		return err
	}
	defer d.Close()
	return printSummary(context.Background(), d, id)
}

func printSummary(ctx context.Context, d *db.DB, id int64) error {
	task, err := d.GetTask(ctx, id)
	if err != nil {
		return err
	}
	ov, err := d.Overview(ctx, id)
	if err != nil {
		return err
	}
	fmt.Printf("\n=== task #%d [%s] %s ===\n", task.ID, task.Status, task.Goal)
	fmt.Println("Goals:")
	for _, g := range ov.Goals {
		fmt.Printf("  #%d [%s] %s\n", g.ID, g.State, g.Title)
	}
	fmt.Printf("Work: %d open, %d running, %d done, %d blocked, %d exhausted\n",
		ov.FrontierOpen, ov.WorkCounts["running"], ov.WorkCounts["done"],
		ov.WorkCounts["blocked"], ov.WorkCounts["exhausted"])
	for _, w := range ov.OpenWork {
		fmt.Printf("  open   #%d %s\n", w.ID, w.Title)
	}
	for _, w := range ov.RunningWork {
		fmt.Printf("  running #%d %s\n", w.ID, w.Title)
	}
	if len(ov.RecentFacts) > 0 {
		fmt.Println("Facts:")
		for _, f := range ov.RecentFacts {
			fmt.Printf("  #%d [%s/%s] %s\n", f.ID, f.Provenance, f.Confidence, f.Title)
		}
	}
	ev, err := d.ListEvidence(ctx, id, 0, 50)
	if err == nil && len(ev) > 0 {
		fmt.Println("Evidence:")
		for _, e := range ev {
			fmt.Printf("  #%d %s exit=%d cmd=%q\n", e.ID, e.Kind, e.ExitCode, e.Command)
		}
	}
	return nil
}

func roleTag(role string) string {
	if role == "" {
		return "sys"
	}
	return role
}

func firstN(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8790", "listen address")
	dbPath := dbFlag(fs)
	web := fs.String("web", "", "directory of built frontend assets (empty = API only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	d, err := db.Open(*dbPath)
	if err != nil {
		return err
	}
	defer d.Close()

	// The LLM is resolved per session from settings (env fallback): without
	// credentials the API and UI still work and new tasks idle until one
	// exists (settings can be saved from the UI at any time).
	eng := loop.New(d, func(ctx context.Context) (llm.Provider, error) {
		return loop.ResolveProvider(ctx, d)
	}, loop.Options{})
	srv := server.New(d, eng, *web)
	return server.Run(*addr, srv.Handler())
}
