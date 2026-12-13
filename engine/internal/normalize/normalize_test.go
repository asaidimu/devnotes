package normalize

import "testing"

func TestLineComments(t *testing.T) {
	r := Region{
		Raw:       "// @note #x observation : Title\n// @author jane\n//\n// body text\n//     indented",
		StartLine: 10,
		StartCol:  0,
		LineStyle: true,
	}
	content, m := Normalize(r)
	want := "@note #x observation : Title\n@author jane\n\nbody text\n    indented"
	if content != want {
		t.Fatalf("content:\n got %q\nwant %q", content, want)
	}
	// header line 10 -> source line 10, col shift 3 ("// ")
	sl, sc, _, _ := m.MapRange(0, 0, 0, 0)
	if sl != 10 || sc != 3 {
		t.Fatalf("map[0,0] = %d,%d want 10,3", sl, sc)
	}
	// last line -> source line 14, shift 3 ("// " removed)
	sl, sc, _, _ = m.MapRange(4, 0, 4, 0)
	if sl != 14 || sc != 3 {
		t.Fatalf("map[4,0] = %d,%d want 14,3", sl, sc)
	}
}

func TestLineCommentsIndented(t *testing.T) {
	r := Region{
		Raw:       "// @note #x observation : Title\n// body",
		StartLine: 10,
		StartCol:  4,
		LineStyle: true,
	}
	content, m := Normalize(r)
	want := "@note #x observation : Title\nbody"
	if content != want {
		t.Fatalf("content:\n got %q\nwant %q", content, want)
	}
	// The host's indentation precedes the stripped marker: 4 + len("// ").
	sl, sc, _, _ := m.MapRange(0, 0, 0, 0)
	if sl != 10 || sc != 7 {
		t.Fatalf("map[0,0] = %d,%d want 10,7", sl, sc)
	}
	sl, sc, _, _ = m.MapRange(1, 0, 1, 0)
	if sl != 11 || sc != 7 {
		t.Fatalf("map[1,0] = %d,%d want 11,7", sl, sc)
	}
}

func TestLineCommentNoSpace(t *testing.T) {
	r := Region{Raw: "//@note #x observation : T", StartLine: 0, StartCol: 0, LineStyle: true}
	content, _ := Normalize(r)
	if content != "@note #x observation : T" {
		t.Fatalf("got %q", content)
	}
}

func TestLineCommentsArbitraryDirectivePadding(t *testing.T) {
	r := Region{
		Raw:       "//     @note #x observation : Title\n//\t\t@status open\n//    indented body",
		StartLine: 3,
		StartCol:  2,
		LineStyle: true,
	}
	content, m := Normalize(r)
	want := "@note #x observation : Title\n@status open\n   indented body"
	if content != want {
		t.Fatalf("content:\n got %q\nwant %q", content, want)
	}
	// Host indent 2 + "//" + the 5 spaces before @note.
	if _, sc, _, _ := m.MapRange(0, 0, 0, 0); sc != 9 {
		t.Fatalf("header map col = %d, want 9", sc)
	}
	// Host indent 2 + "//" + one stripped space + the tab padding before @status.
	if _, sc, _, _ := m.MapRange(1, 0, 1, 0); sc != 6 {
		t.Fatalf("directive map col = %d, want 6", sc)
	}
	// Body indentation after the marker is preserved.
	if _, sc, _, _ := m.MapRange(2, 0, 2, 0); sc != 5 {
		t.Fatalf("body map col = %d, want 5", sc)
	}
}

func TestBlockCommentArbitraryDirectivePadding(t *testing.T) {
	r := Region{
		Raw: "/*\n" +
			" *     @note #x observation : Title\n" +
			" *          @status open\n" +
			" *   indented body\n" +
			" */",
		StartLine:  8,
		StartCol:   4,
		BlockStyle: true,
	}
	content, m := Normalize(r)
	want := "@note #x observation : Title\n@status open\n  indented body"
	if content != want {
		t.Fatalf("content:\n got %q\nwant %q", content, want)
	}
	// Interior lines already carry their full source indentation, so the
	// shift is just the marker plus alignment padding.
	if _, sc, _, _ := m.MapRange(0, 0, 0, 0); sc != 7 {
		t.Fatalf("header map col = %d, want 7", sc)
	}
	if _, sc, _, _ := m.MapRange(1, 0, 1, 0); sc != 12 {
		t.Fatalf("directive map col = %d, want 12", sc)
	}
	if _, sc, _, _ := m.MapRange(2, 0, 2, 0); sc != 3 {
		t.Fatalf("body map col = %d, want 3", sc)
	}
}

func TestBlockComment(t *testing.T) {
	r := Region{
		Raw:        "/*\n     * @note #x observation : Title\n     * @author jane\n     *\n     *     indented\n */",
		StartLine:  20,
		StartCol:   4,
		BlockStyle: true,
	}
	content, m := Normalize(r)
	want := "@note #x observation : Title\n@author jane\n\n    indented"
	if content != want {
		t.Fatalf("content:\n got %q\nwant %q", content, want)
	}
	// Interior lines are full source lines, so the shift is just the
	// decorative marker (5 spaces + '*', plus one space).
	sl, sc, _, _ := m.MapRange(0, 0, 0, 0)
	if sl != 21 || sc != 7 {
		t.Fatalf("map[0,0] = %d,%d want 21,7", sl, sc)
	}
}

func TestBlockNoDecoration(t *testing.T) {
	r := Region{
		Raw:        "/*\n @note #x observation : T\n body\n*/",
		StartLine:  0,
		StartCol:   0,
		BlockStyle: true,
	}
	content, _ := Normalize(r)
	want := "@note #x observation : T\n body"
	if content != want {
		t.Fatalf("got %q want %q", content, want)
	}
}

func TestSingleLineBlock(t *testing.T) {
	r := Region{Raw: "/* @note #x observation : T */", StartLine: 0, StartCol: 0, BlockStyle: true}
	content, m := Normalize(r)
	if content != "@note #x observation : T" {
		t.Fatalf("got %q", content)
	}
	// Skip "/*" plus the optional space after it.
	_, sc, _, _ := m.MapRange(0, 0, 0, 0)
	if sc != 3 {
		t.Fatalf("map[0,0] col = %d, want 3", sc)
	}
}

func TestSingleLineBlockIndented(t *testing.T) {
	r := Region{Raw: "/* @note #x observation : T */", StartLine: 5, StartCol: 1, BlockStyle: true}
	content, m := Normalize(r)
	if content != "@note #x observation : T" {
		t.Fatalf("got %q", content)
	}
	// One byte of host indentation precedes "/*" and the optional space.
	sl, sc, _, _ := m.MapRange(0, 0, 0, 0)
	if sl != 5 || sc != 4 {
		t.Fatalf("map[0,0] = %d,%d want 5,4", sl, sc)
	}
}
