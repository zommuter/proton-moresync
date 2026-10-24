// regression-guard (passes today): no open roadmap item.
//
// This file MECHANIZES the Phase 3 build gate that ARCHITECTURE.md ("Phasing" /
// "Gate spec") states in prose: no write path to Proton is implemented until the
// rehearsal round-trip harness of
// docs/meeting-notes/2026-06-15-1707-phase3-rehearsal-harness.md is green against a
// throwaway test account. Until then, this binary is READ-ONLY against the account.
//
// Why a test and not a comment: two-way sync can corrupt a live Proton account, and a
// prose rule in a doc nobody re-reads is not a gate. An accidental write call -- a
// copy-pasted go-proton-api example, a "while I'm here" cleanup, an LLM session that
// read only the roadmap -- is exactly the change this must refuse. When the gate
// legitimately opens, DELETE this file in the same commit that lands the harness, so
// opening the gate is a visible, reviewed act rather than a silent one.
//
// The guard carries its own positive control (TestProtonWriteDetectorFiresOnAWrite):
// a detector that cannot fail is indistinguishable from one that is always green, and
// the thing most likely to break here is the detector itself, not the sources.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// protonWriteMethod matches the go-proton-api method-name family that MUTATES
// account-side contact or calendar state. It is deliberately keyed on the Proton
// DOMAIN noun as well as the verb: a bare /^(Create|Update|Delete)/ would flag
// os.Create, keyring Delete and every local file write, and a guard that cries wolf
// gets deleted rather than obeyed.
var protonWriteMethod = regexp.MustCompile(
	`^(Create|Update|Delete|Put|Patch|Post|Import|Upload)` +
		`(Contact|Contacts|ContactEmail|ContactEmails|Calendar|Calendars|` +
		`CalendarEvent|CalendarEvents|Event|Events|CalendarKey|CalendarKeys|` +
		`CalendarMember|CalendarMembers|Label|Labels)[A-Za-z]*$`)

// findProtonWriteCalls returns "pos: Method" for every call in src whose selector
// method name looks like a Proton contact/calendar mutation.
func findProtonWriteCalls(fset *token.FileSet, src []byte, filename string) []string {
	var hits []string
	f, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
	if err != nil {
		// A source that does not parse cannot be cleared by this guard. Report it as a
		// hit rather than returning an empty (clean-looking) slice -- a check that
		// cannot compute its answer must never read as "nothing to see here".
		return []string{filename + ": UNPARSEABLE: " + err.Error()}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if protonWriteMethod.MatchString(sel.Sel.Name) {
			hits = append(hits, fset.Position(sel.Sel.Pos()).String()+": "+sel.Sel.Name)
		}
		return true
	})
	return hits
}

// TestNoProtonWritePathUntilGateOpens -- the shipped sources contain no Proton
// contact/calendar mutation call.
func TestNoProtonWritePathUntilGateOpens(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "cmd", "backup")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	fset := token.NewFileSet()
	scanned := 0
	var hits []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		scanned++
		hits = append(hits, findProtonWriteCalls(fset, src, path)...)
	}

	// Fixture sanity: if the glob silently matched nothing, the "clean" verdict below
	// would be vacuous. main.go alone guarantees a non-zero count.
	if scanned < 3 {
		t.Fatalf("scanned only %d non-test .go files in %s -- the guard is not reaching the sources", scanned, dir)
	}
	if len(hits) != 0 {
		t.Errorf("Proton write call(s) found while the Phase 3 gate is still closed:\n  %s\n"+
			"If the rehearsal harness is now green and the gate is open, delete this file "+
			"in the commit that lands the harness.", strings.Join(hits, "\n  "))
	}
}

// TestProtonWriteDetectorFiresOnAWrite -- positive control for the detector above.
// Several distinct shapes, so that making this pass by special-casing one of them is
// harder than implementing the real check (triangulation).
func TestProtonWriteDetectorFiresOnAWrite(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want bool
	}{
		{"direct client call", `c.CreateContacts(ctx, req)`, true},
		{"method on a field", `b.client.UpdateCalendarEvent(ctx, id, req)`, true},
		{"delete event", `cl.DeleteCalendarEvents(ctx, ids)`, true},
		{"import contacts", `cl.ImportContacts(ctx, cards)`, true},
		{"nested in an if", `if _, err := c.PutContact(ctx, x); err != nil { _ = err }`, true},
		// Negative cases: the local/stdlib verbs the guard must NOT flag, or the Go
		// sources it protects would be unmaintainable.
		{"os.Create", `f, _ := os.Create(p); _ = f`, false},
		{"keyring delete", `kr.Delete(key)`, false},
		{"local helper", `tree.CreateDir(p)`, false},
		{"read-only fetch", `c.GetAllContacts(ctx)`, false},
	} {
		src := "package p\n\nimport \"os\"\n\nvar _ = os.Open\n\nfunc f() {\n\t" + tc.body + "\n}\n"
		got := findProtonWriteCalls(token.NewFileSet(), []byte(src), "synthetic.go")
		if (len(got) > 0) != tc.want {
			t.Errorf("%s: detector hits=%v, want fired=%v (body: %s)", tc.name, got, tc.want, tc.body)
		}
	}
}
