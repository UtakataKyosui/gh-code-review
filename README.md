# gh-code-review

A GitHub CLI extension that enforces structured PR reviews with mandatory code suggestions.

Claude Code tends to post a single comment without `suggestion` blocks. This tool acts as a gatekeeper: it validates Claude's JSON output before posting it to GitHub, rejecting reviews that skip inline suggestions.

## Install

```bash
gh extension install UtakataKyosui/gh-code-review
```

## Workflow

```bash
# 1. Generate a Claude prompt (includes PR diff + schema + review rules)
gh code-review prompt 123 | claude --print > review.json

# 2. Validate without posting
gh code-review validate -f review.json --pr 123

# 3. Post to GitHub
gh code-review post 123 -f review.json
```

## Validation rules

| # | Rule |
|---|---|
| 1 | `event`, `summary`, `comments` are required |
| 2 | `summary` must not contain ` ```suggestion ` blocks |
| 3 | Minimum comment count scales with changed-file count (≤4→1, 5-20→3, 21+→5) |
| 4a | Each comment needs `suggestion` OR `skip_suggestion: true` + `reason` |
| 4b | `skip_suggestion: true` without `reason` is rejected |
| 4c | More than 50% skip_suggestion triggers a warning (error with `--strict`) |

## Commands

```
gh code-review schema                      Print JSON Schema (pass to Claude)
gh code-review prompt <PR>                 Generate Claude-ready prompt for PR
gh code-review validate -f <file> [flags]  Validate JSON without posting
gh code-review post <PR> -f <file> [flags] Validate and post review
```

### Flags

| Flag | Commands | Description |
|---|---|---|
| `-f <file>` | validate, post | Review JSON file path (required) |
| `--pr <N>` | validate | PR number for diff-range check |
| `--min-comments <N>` | validate, post | Override minimum comment count |
| `--strict` | validate, post | Treat warnings as errors |
| `--dry-run` | post | Print API payload without posting |

## Review JSON format

```jsonc
{
  "$schema": "gh-code-review/v1",
  "event": "REQUEST_CHANGES",
  "summary": "Found 2 issues:\n1. Missing null check\n2. Unnecessary allocation",
  "comments": [
    {
      "path": "src/foo.go",
      "line": 42,
      "body": "This will panic if user is nil.",
      "suggestion": "if user == nil {\n\treturn nil, ErrNotFound\n}\nreturn user.Name, nil"
    },
    {
      "path": "src/design.md",
      "line": 1,
      "body": "The proposed architecture has scaling concerns.",
      "skip_suggestion": true,
      "reason": "design-discussion"
    }
  ]
}
```

See `gh code-review schema` for the full JSON Schema.
