package utils

import (
	"strings"
	"testing"

	"charm.land/glamour/v2"
)

func TestWrapCodeBlockNoTrailingNewline(t *testing.T) {
	wrapped := WrapCodeBlock("fmt.Println(1)", ".go")

	r, err := glamour.NewTermRenderer(glamour.WithStylePath("notty"))
	if err != nil {
		t.Fatalf("NewTermRenderer: %v", err)
	}
	out, err := r.Render(wrapped)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if strings.Contains(out, "```") {
		t.Fatalf("rendered output leaked literal closing fence:\n%s", out)
	}
	if !strings.Contains(out, "fmt.Println(1)") {
		t.Fatalf("rendered output missing code content:\n%s", out)
	}
}

func TestWrapCodeBlockEmbeddedBackticks(t *testing.T) {
	src := "before\n```\n# heading\n```\nafter\n"
	wrapped := WrapCodeBlock(src, ".txt")

	if !strings.HasPrefix(wrapped, "````.txt\n") {
		t.Fatalf("expected 4-backtick opening fence, got:\n%s", wrapped)
	}
	if !strings.HasSuffix(wrapped, "\n````") {
		t.Fatalf("expected 4-backtick closing fence on its own line, got:\n%s", wrapped)
	}

	r, err := glamour.NewTermRenderer(glamour.WithStylePath("notty"))
	if err != nil {
		t.Fatalf("NewTermRenderer: %v", err)
	}
	out, err := r.Render(wrapped)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(out, "```") || !strings.Contains(out, "# heading") || !strings.Contains(out, "after") {
		t.Fatalf("rendered output should preserve inner backticks and literal heading inside code block:\n%s", out)
	}
}

func TestWrapCodeBlockNormalAndEmpty(t *testing.T) {
	if got, want := WrapCodeBlock("a\n", ".go"), "```.go\na\n```"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := WrapCodeBlock("", ".go"), "```.go\n```"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
