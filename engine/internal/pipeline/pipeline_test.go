package pipeline

import (
	"strings"
	"testing"

	"github.com/asaidimu/devnotes/engine/internal/model"
	"github.com/asaidimu/devnotes/engine/internal/validate"
)

func hasCode(ds []validate.WSDiag, code string) bool {
	for _, d := range ds {
		if d.Code == code {
			return true
		}
	}
	return false
}

func TestEnsureTerminator(t *testing.T) {
	cases := map[string]string{
		"@note #a observation : T\n\n":         "@note #a observation : T\n\n",
		"@note #a observation : T\n":           "@note #a observation : T\n",
		"@note #a observation : T":             "@note #a observation : T\n",
		"@note #a observation : T\n\nbody\n":   "@note #a observation : T\n\nbody\n",
		"@note #a observation : T\n\nbody\n\n": "@note #a observation : T\n\nbody\n\n",
	}
	for in, want := range cases {
		if got := ensureTerminator(in); got != want {
			t.Fatalf("ensureTerminator(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckFileDNMissingTitle(t *testing.T) {
	res, err := CheckFile("a.dn", ".dn", []byte("@note #x observation : \n@see #ghost\n\nbody\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !hasPipe(&res, "MISSING_TITLE") {
		t.Fatalf("expected MISSING_TITLE, got %+v", res.Diags)
	}
}

func hasPipe(res *FileResult, code string) bool {
	for _, d := range res.Diags {
		if d.Code == code {
			return true
		}
	}
	return false
}

func TestCheckFileGoLineComment(t *testing.T) {
	src := "package p\n\n" +
		"// @note #g observation : From Go\n" +
		"// body line\n" +
		"func F() {}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	n := res.NoteLocs[0].Note
	if n.ID != "#g" || n.Title != "From Go" {
		t.Fatalf("bad note: %+v", n)
	}
	// Header at source line 2, col 3 ("// ").
	r := n.Range
	if r.StartLine != 2 || r.StartCol != 3 {
		t.Fatalf("range %+v, want start 2,3", r)
	}
}

func TestCheckFileGoIndentedLineComment(t *testing.T) {
	src := "package p\n\n" +
		"func F() {\n" +
		"\t// @note #g observation : Indented\n" +
		"\t// @status open\n" +
		"\t// body line\n" +
		"}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	loc := res.NoteLocs[0]
	n := loc.Note
	// Header at source line 3, col 4 ("\t// ").
	if n.Range.StartLine != 3 || n.Range.StartCol != 4 {
		t.Fatalf("range %+v, want start 3,4", n.Range)
	}
	if len(loc.Prefixes) < 3 || loc.Prefixes[0] != "\t// " {
		t.Fatalf("prefixes %q, want first \"\\t// \"", loc.Prefixes)
	}
}

func TestCheckFileGoIndentedBlockComment(t *testing.T) {
	src := "package p\n\n" +
		"func F() {\n" +
		"\t/*\n" +
		"\t * @note #b observation : Indented\n" +
		"\t * body line\n" +
		"\t */\n" +
		"}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	loc := res.NoteLocs[0]
	n := loc.Note
	// Header at source line 4, col 4 ("\t * ").
	if n.Range.StartLine != 4 || n.Range.StartCol != 4 {
		t.Fatalf("range %+v, want start 4,4", n.Range)
	}
	if len(loc.Prefixes) < 2 || loc.Prefixes[0] != "\t * " {
		t.Fatalf("prefixes %q, want first \"\\t * \"", loc.Prefixes)
	}
}

func TestCheckFileDNIndentedDirectiveStaysBody(t *testing.T) {
	src := "@note #x observation : Title\n  @status open\n"
	res, err := CheckFile("a.dn", ".dn", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	n := res.NoteLocs[0].Note
	if n.HasStatus {
		t.Fatalf("indented @status in .dn must remain body, got status %q", n.Status)
	}
	if !strings.Contains(n.Body, "  @status open") {
		t.Fatalf("body lost indented directive-looking line: %q", n.Body)
	}
}

func TestCheckFileGoArbitraryDirectivePadding(t *testing.T) {
	src := "package p\n\n" +
		"//        @note #i observation : Indented\n" +
		"//            @status open\n" +
		"func F() {}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	n := res.NoteLocs[0].Note
	if !n.HasStatus || n.Status != "open" {
		t.Fatalf("indented @status not recognized: HasStatus=%v Status=%q", n.HasStatus, n.Status)
	}
	// "@note" sits at source column 10: "//" + 8 spaces.
	if n.Range.StartLine != 2 || n.Range.StartCol != 10 {
		t.Fatalf("range %+v, want start 2,10", n.Range)
	}
}

func TestCheckFileGoSingleLineBlockComment(t *testing.T) {
	src := "package p\n\n" +
		"func F() {\n" +
		"\t/* @note #s observation : Single */\n" +
		"}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	loc := res.NoteLocs[0]
	n := loc.Note
	if n.Range.StartLine != 3 || n.Range.StartCol != 4 {
		t.Fatalf("range %+v, want start 3,4", n.Range)
	}
	if n.Range.EndLine != 3 || n.Range.EndCol <= n.Range.StartCol {
		t.Fatalf("range %+v, want a non-empty span on line 3", n.Range)
	}
	if len(loc.Prefixes) == 0 || loc.Prefixes[0] != "\t/* " {
		t.Fatalf("prefixes %q, want first \"\\t/* \"", loc.Prefixes)
	}
}

func TestCheckFileGoBlockComment(t *testing.T) {
	src := "package p\n\n" +
		"/*\n" +
		" * @note #b observation : From block\n" +
		" */\n" +
		"func F() {}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	r := res.NoteLocs[0].Note.Range
	if r.StartLine != 3 || r.StartCol != 3 {
		t.Fatalf("range %+v, want start 3,3", r)
	}
}

func TestCheckFileGoIgnoresOrdinaryComments(t *testing.T) {
	src := "package p\n\n" +
		"// This is just a normal comment.\n" +
		"func F() {}\n\n" +
		"// TODO: fix this later\n" +
		"// another line\n" +
		"func G() {}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 0 {
		t.Fatalf("want no notes, got %+v", res.NoteLocs)
	}
	if len(res.Diags) != 0 {
		t.Fatalf("want no diagnostics, got %+v", res.Diags)
	}
}

func TestCheckFileGoSkipsProseBeforeNote(t *testing.T) {
	src := "package p\n\n" +
		"// Explanation about this function.\n" +
		"// @note #mix todo : A note after prose\n" +
		"//\n" +
		"// body\n" +
		"func F() {}\n"
	res, err := CheckFile("a.go", ".go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NoteLocs) != 1 {
		t.Fatalf("want 1 note, got %d", len(res.NoteLocs))
	}
	if len(res.Diags) != 0 {
		t.Fatalf("want no diagnostics, got %+v", res.Diags)
	}
	n := res.NoteLocs[0].Note
	if n.Range.StartLine != 3 || n.Range.StartCol != 3 {
		t.Fatalf("range %+v, want start 3,3", n.Range)
	}
}

func TestCheckFileDNStillReportsStrayText(t *testing.T) {
	res, err := CheckFile("a.dn", ".dn", []byte("not a note\n\n@note #x observation : T\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !hasPipe(&res, "INVALID_HEADER") {
		t.Fatalf("expected INVALID_HEADER for stray text, got %+v", res.Diags)
	}
}

func TestCheckFileTSExtractionNoFalsePositives(t *testing.T) {
	src := "// @note #s observation : Real note\n" +
		"const url = \"https://x.example/a//b\"; // skip this\n" +
		"const re = /a\\/\\/b/.source; // skip this too\n" +
		"const t = `t ${'//n'} ${1 / 2}`; // also skip\n"
	res, err := CheckFile("a.ts", ".ts", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range res.NoteLocs {
		if n.Note.ID != "#s" {
			t.Fatalf("unexpected note: %+v", n.Note)
		}
	}
}

func TestWorkspaceMappedRefs(t *testing.T) {
	a, err := CheckFile("a.dn", ".dn", []byte("@note #a observation : A\n@see #nope\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	ns := append([]validate.NoteLoc{}, a.NoteLocs...)
	ws := validate.CheckWorkspace(ns)
	if !hasCode(ws, "UNRESOLVED_REFERENCE") {
		t.Fatalf("expected UNRESOLVED_REFERENCE, got %+v", ws)
	}
	// The ref diagnostic must point at the source position of the @see value.
	for _, d := range ws {
		if d.Code == "UNRESOLVED_REFERENCE" {
			if d.File != "a.dn" || d.Range.StartLine != 1 || d.Range.StartCol != 5 {
				t.Fatalf("bad mapped ref range: %+v", d)
			}
		}
	}
}

func TestCheckFileSourceLines(t *testing.T) {
	res, err := CheckFile("a.dn", ".dn", []byte("@note #x observation : T\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Lines()[0]) != "@note #x observation : T" {
		t.Fatalf("line 0: %q", res.Lines()[0])
	}
}

func sampleNote(t *testing.T) model.Note {
	t.Helper()
	res, err := CheckFile("a.dn", ".dn", []byte("@note #x observation : T\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	return res.NoteLocs[0].Note
}
