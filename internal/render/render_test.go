package render_test

import (
	"strings"
	"testing"

	"github.com/UtakataKyosui/gh-code-review/internal/render"
	"github.com/UtakataKyosui/gh-code-review/internal/schema"
)

func TestBuildWithSuggestion(t *testing.T) {
	rev := &schema.Review{
		Event:   schema.EventComment,
		Summary: "Looks good overall.",
		Comments: []schema.Comment{
			{Path: "src/foo.go", Line: 10, Body: "nil check missing", Suggestion: "if x == nil { return }"},
		},
	}
	payload := render.Build(rev)

	if payload.Body != "Looks good overall." {
		t.Errorf("unexpected body: %s", payload.Body)
	}
	if len(payload.Comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(payload.Comments))
	}
	c := payload.Comments[0]
	if c.Path != "src/foo.go" || c.Line != 10 {
		t.Errorf("unexpected path/line: %s:%d", c.Path, c.Line)
	}
	if !strings.Contains(c.Body, "```suggestion") {
		t.Error("expected suggestion block in comment body")
	}
	if !strings.Contains(c.Body, "if x == nil { return }") {
		t.Error("suggestion content not found in comment body")
	}
	if c.Side != "RIGHT" {
		t.Errorf("expected RIGHT side, got %s", c.Side)
	}
}

func TestBuildSkipSuggestion(t *testing.T) {
	rev := &schema.Review{
		Event:   schema.EventComment,
		Summary: "ok",
		Comments: []schema.Comment{
			{Path: "a.go", Line: 1, Body: "design issue", SkipSuggestion: true, Reason: "design-discussion"},
		},
	}
	payload := render.Build(rev)
	c := payload.Comments[0]
	if strings.Contains(c.Body, "```suggestion") {
		t.Error("should not contain suggestion block")
	}
	if !strings.Contains(c.Body, "skip-reason: design-discussion") {
		t.Error("expected skip-reason comment in body")
	}
}

func TestBuildMultiLineComment(t *testing.T) {
	rev := &schema.Review{
		Event:   schema.EventComment,
		Summary: "ok",
		Comments: []schema.Comment{
			{Path: "b.go", Line: 20, StartLine: 15, Side: "LEFT", Body: "refactor this block", Suggestion: "// new impl"},
		},
	}
	payload := render.Build(rev)
	c := payload.Comments[0]
	if c.StartLine != 15 {
		t.Errorf("expected start_line 15, got %d", c.StartLine)
	}
	if c.Side != "LEFT" {
		t.Errorf("expected LEFT, got %s", c.Side)
	}
}

func TestSuggestionTrailingNewline(t *testing.T) {
	rev := &schema.Review{
		Event:   schema.EventComment,
		Summary: "ok",
		Comments: []schema.Comment{
			{Path: "c.go", Line: 5, Body: "fix", Suggestion: "return err\n"},
		},
	}
	payload := render.Build(rev)
	body := payload.Comments[0].Body
	// should not double-newline at end of suggestion
	if strings.Contains(body, "return err\n\n```") {
		t.Error("double newline before closing fence")
	}
	if !strings.HasSuffix(body, "```") {
		t.Errorf("body should end with ``` fence, got: %q", body)
	}
}
