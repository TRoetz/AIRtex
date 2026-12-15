package playbook

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.order) < 110 {
		t.Errorf("loaded only %d files, expected 110+", len(l.order))
	}
	if len(l.groups) < 18 {
		t.Errorf("loaded %d groups, expected >=18", len(l.groups))
	}
	if l.byPath["Templates/ADR-Template.md"] == nil {
		t.Error("ADR template missing")
	}
	if l.Name() == "" {
		t.Error("empty library name")
	}
	// Groups must be ordered: Templates first, then volumes.
	if l.groups[0].Name != "Templates" {
		t.Errorf("first group = %q, want Templates", l.groups[0].Name)
	}
}

func TestSearchFindsStandard(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	hits := l.Search("test strategy", 20)
	if len(hits) == 0 {
		t.Fatal("no hits for 'test strategy'")
	}
	var found bool
	for _, h := range hits {
		if h.Excerpt == "" || h.Line < 1 {
			t.Errorf("hit %+v missing excerpt/line", h)
		}
		if strings.Contains(h.Path, "Volume 6") || strings.Contains(h.Path, "Volume 11") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a DevSecOps/delivery hit, got %d hits in other files", len(hits))
	}
	// Per-file spread: no document dominates the results.
	per := map[string]int{}
	for _, h := range hits {
		per[h.Path]++
		if per[h.Path] > maxSearchPerFile {
			t.Errorf("%s has %d hits, cap is %d", h.Path, per[h.Path], maxSearchPerFile)
		}
	}
}

func TestSectionExtraction(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	const v7 = "Volume 7 - Architecture Standards/1. Solution Design Standards.md"
	out, err := l.Section(v7, "1.0")
	if err != nil {
		t.Fatalf("Section 1.0: %v", err)
	}
	if !strings.Contains(out, "Introduction") {
		t.Errorf("section 1.0 does not contain 'Introduction': %.200s", out)
	}
	// A parent section must stop before the next same-level section.
	out, err = l.Section(v7, "1")
	if err != nil {
		t.Fatalf("Section 1: %v", err)
	}
	if !strings.Contains(out, "Solution Design") {
		t.Errorf("section 1 missing its title: %.200s", out)
	}
	if _, err := l.Section(v7, "999.9"); err == nil {
		t.Error("expected error for nonexistent section")
	}
}

func TestReadResolveByBasename(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	out, err := l.Read("1. Solution Design Standards.md", 0)
	if err != nil {
		t.Fatalf("Read by basename: %v", err)
	}
	if !strings.Contains(out, "Solution Design") {
		t.Error("basename read returned wrong file")
	}
	// Truncation marker.
	long, err := l.Read("INDEX.md", 100)
	if err != nil {
		t.Fatalf("Read INDEX: %v", err)
	}
	if !strings.Contains(long, "truncated") {
		t.Error("missing truncation marker")
	}
	if _, err := l.Read("definitely-not-a-file.md", 0); err == nil {
		t.Error("expected error for unknown path")
	}
}

func TestTraversalBlocked(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, p := range []string{"../../etc/passwd", "..\\..\\windows\\win.ini", "content/../manifest.json"} {
		if _, err := l.Read(p, 0); err == nil {
			t.Errorf("read outside the library succeeded: %q", p)
		}
	}
}

func TestTemplate(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	out, err := l.Template("ADR")
	if err != nil {
		t.Fatalf("Template(ADR): %v", err)
	}
	if !strings.Contains(out, "## Status") || !strings.Contains(out, "## Context") {
		t.Error("ADR template content looks wrong")
	}
	if _, err := l.Template("no-such-template"); err == nil {
		t.Error("expected error for unknown template")
	}
	got := l.Templates()
	if len(got) != 1 || len(got[0].Files) < 10 {
		t.Errorf("Templates() = %+v", got)
	}
}

func TestCatalog(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cat := l.Catalog()
	for _, want := range []string{"Volume 7", "Templates", "ADR-Template.md", "search(query)"} {
		if !strings.Contains(cat, want) {
			t.Errorf("catalog missing %q", want)
		}
	}
}

func TestListGroupFilter(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if all := l.ListGroup(""); len(all) < 18 {
		t.Errorf("ListGroup(\"\") = %d groups", len(all))
	}
	v7 := l.ListGroup("volume 7")
	if len(v7) != 1 || len(v7[0].Files) != 4 {
		t.Errorf("ListGroup(volume 7) = %+v", v7)
	}
	if v7[0].Files[0].Sections == nil {
		t.Error("list should carry parsed sections")
	}
}
