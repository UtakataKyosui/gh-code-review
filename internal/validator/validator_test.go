package validator_test

import (
	"testing"

	"github.com/UtakataKyosui/gh-code-review/internal/schema"
	"github.com/UtakataKyosui/gh-code-review/internal/validator"
)

func comment(path string, line int, suggestion string) schema.Comment {
	return schema.Comment{Path: path, Line: line, Body: "review", Suggestion: suggestion}
}

func skipComment(path string, line int, reason string) schema.Comment {
	return schema.Comment{Path: path, Line: line, Body: "review", SkipSuggestion: true, Reason: reason}
}

func validReview() *schema.Review {
	return &schema.Review{
		Event:    schema.EventComment,
		Summary:  "Overall the PR looks good with a few nits.",
		Comments: []schema.Comment{comment("src/foo.go", 10, "return nil")},
	}
}

func TestValidReview(t *testing.T) {
	res := validator.Validate(validReview(), validator.Options{ChangedFiles: 1})
	if !res.OK() {
		t.Fatalf("expected valid, got errors: %v", res.Errors)
	}
}

func TestSummaryWithSuggestionBlock(t *testing.T) {
	r := validReview()
	r.Summary = "Fix this:\n```suggestion\nreturn nil\n```"
	res := validator.Validate(r, validator.Options{})
	if res.OK() {
		t.Fatal("expected error for suggestion in summary")
	}
	assertContains(t, res.Errors, "[2]")
}

func TestTooFewComments_DynamicThreshold(t *testing.T) {
	// 5 changed files → need 3 comments; give only 1
	r := validReview()
	res := validator.Validate(r, validator.Options{ChangedFiles: 5})
	if res.OK() {
		t.Fatal("expected error for too few comments")
	}
	assertContains(t, res.Errors, "[3]")
}

func TestTooFewComments_ManualMin(t *testing.T) {
	r := validReview()
	res := validator.Validate(r, validator.Options{MinComments: 3})
	if res.OK() {
		t.Fatal("expected error: need 3, have 1")
	}
	assertContains(t, res.Errors, "[3]")
}

func TestCommentMissingSuggestion(t *testing.T) {
	r := validReview()
	r.Comments = append(r.Comments, schema.Comment{
		Path: "src/bar.go", Line: 5, Body: "fix this",
	})
	res := validator.Validate(r, validator.Options{})
	if res.OK() {
		t.Fatal("expected error for missing suggestion")
	}
	assertContains(t, res.Errors, "[4]")
}

func TestSkipSuggestionWithoutReason(t *testing.T) {
	r := validReview()
	r.Comments = append(r.Comments, schema.Comment{
		Path: "src/bar.go", Line: 5, Body: "design issue", SkipSuggestion: true,
	})
	res := validator.Validate(r, validator.Options{})
	if res.OK() {
		t.Fatal("expected error for skip_suggestion with empty reason")
	}
	assertContains(t, res.Errors, "[4]")
}

func TestHighSkipRatioWarning(t *testing.T) {
	r := &schema.Review{
		Event:   schema.EventComment,
		Summary: "Overall ok.",
		Comments: []schema.Comment{
			skipComment("a.go", 1, "design"),
			skipComment("b.go", 2, "design"),
			comment("c.go", 3, "return nil"),
		},
	}
	res := validator.Validate(r, validator.Options{})
	if !res.OK() {
		t.Fatalf("expected OK (warnings only), got errors: %v", res.Errors)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("expected a warning for high skip_suggestion ratio")
	}
}

func TestHighSkipRatioStrictMode(t *testing.T) {
	r := &schema.Review{
		Event:   schema.EventComment,
		Summary: "Overall ok.",
		Comments: []schema.Comment{
			skipComment("a.go", 1, "design"),
			skipComment("b.go", 2, "design"),
			comment("c.go", 3, "return nil"),
		},
	}
	res := validator.Validate(r, validator.Options{Strict: true})
	if res.OK() {
		t.Fatal("expected error in strict mode for high skip ratio")
	}
}

func TestThresholdBoundaries(t *testing.T) {
	cases := []struct {
		changedFiles int
		comments     int
		expectOK     bool
	}{
		{4, 1, true},   // boundary: <=4 needs 1
		{5, 2, false},  // boundary: 5 needs 3
		{5, 3, true},
		{20, 3, true},  // boundary: <=20 needs 3
		{21, 3, false}, // boundary: 21 needs 5
		{21, 5, true},
	}
	for _, tc := range cases {
		comments := make([]schema.Comment, tc.comments)
		for i := range comments {
			comments[i] = comment("x.go", i+1, "fix")
		}
		r := &schema.Review{Event: schema.EventComment, Summary: "ok", Comments: comments}
		res := validator.Validate(r, validator.Options{ChangedFiles: tc.changedFiles})
		if res.OK() != tc.expectOK {
			t.Errorf("changedFiles=%d comments=%d: expected OK=%v got OK=%v, errors=%v",
				tc.changedFiles, tc.comments, tc.expectOK, res.OK(), res.Errors)
		}
	}
}

func assertContains(t *testing.T, msgs []string, prefix string) {
	t.Helper()
	for _, m := range msgs {
		if len(m) >= len(prefix) && m[:len(prefix)] == prefix {
			return
		}
	}
	t.Fatalf("expected message starting with %q in: %v", prefix, msgs)
}
