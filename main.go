package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/UtakataKyosui/gh-code-review/internal/ghclient"
	"github.com/UtakataKyosui/gh-code-review/internal/prompt"
	"github.com/UtakataKyosui/gh-code-review/internal/render"
	"github.com/UtakataKyosui/gh-code-review/internal/schema"
	"github.com/UtakataKyosui/gh-code-review/internal/validator"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	var err error
	switch os.Args[1] {
	case "schema":
		err = cmdSchema()
	case "prompt":
		err = cmdPrompt(os.Args[2:])
	case "validate":
		err = cmdValidate(os.Args[2:])
	case "post":
		err = cmdPost(os.Args[2:])
	case "version":
		fmt.Println("gh-code-review v0.1.0")
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand: %s\n", os.Args[1])
		usage()
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `gh code-review — structured PR review with mandatory suggestions

USAGE:
  gh code-review schema                      Print JSON Schema to stdout
  gh code-review prompt <PR>                 Generate Claude prompt for a PR
  gh code-review validate -f <file> [flags]  Validate review JSON without posting
  gh code-review post <PR> -f <file> [flags] Validate and post review to GitHub

FLAGS (validate / post):
  -f string        Path to review JSON file (required)
  --pr int         PR number for diff-range validation (validate only)
  --min-comments   Override minimum comment count
  --strict         Treat warnings as errors
  --dry-run        (post only) Print API payload without posting`)
}

// cmdSchema prints the embedded JSON Schema.
func cmdSchema() error {
	fmt.Println(string(schema.SchemaJSON))
	return nil
}

// cmdPrompt fetches PR info and prints a Claude-ready prompt.
func cmdPrompt(args []string) error {
	fs := flag.NewFlagSet("prompt", flag.ExitOnError)
	fs.Parse(args)
	if fs.NArg() < 1 {
		return fmt.Errorf("usage: gh code-review prompt <PR>")
	}
	prNum, err := strconv.Atoi(fs.Arg(0))
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", fs.Arg(0))
	}

	client, err := ghclient.New()
	if err != nil {
		return err
	}
	pr, err := client.GetPR(prNum)
	if err != nil {
		return err
	}
	files, err := client.GetFiles(prNum)
	if err != nil {
		return err
	}
	diff := ghclient.BuildDiff(files)

	repoOwner, repoName := client.RepoOwner(), client.RepoName()
	p, err := prompt.Build(repoOwner, repoName, prompt.PRData{
		Number:       prNum,
		Title:        pr.Title,
		Author:       pr.User.Login,
		ChangedFiles: pr.ChangedFiles,
		Diff:         diff,
	})
	if err != nil {
		return err
	}
	fmt.Print(p)
	return nil
}

// cmdValidate validates a review JSON file without posting.
func cmdValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	file := fs.String("f", "", "review JSON file path")
	prNum := fs.Int("pr", 0, "PR number for diff-range validation")
	minComments := fs.Int("min-comments", 0, "override minimum comment count")
	strict := fs.Bool("strict", false, "treat warnings as errors")
	fs.Parse(args)

	if *file == "" {
		return fmt.Errorf("missing required flag: -f <review.json>")
	}

	rev, err := loadReview(*file)
	if err != nil {
		return err
	}

	opts := validator.Options{
		MinComments: *minComments,
		Strict:      *strict,
	}

	if *prNum > 0 {
		client, err := ghclient.New()
		if err != nil {
			return err
		}
		pr, err := client.GetPR(*prNum)
		if err != nil {
			return err
		}
		opts.ChangedFiles = pr.ChangedFiles
	}

	res := validator.Validate(rev, opts)
	printValidationResult(res)
	if !res.OK() {
		os.Exit(1)
	}
	return nil
}

// cmdPost validates and posts the review to GitHub.
func cmdPost(args []string) error {
	fs := flag.NewFlagSet("post", flag.ExitOnError)
	file := fs.String("f", "", "review JSON file path")
	minComments := fs.Int("min-comments", 0, "override minimum comment count")
	strict := fs.Bool("strict", false, "treat warnings as errors")
	dryRun := fs.Bool("dry-run", false, "print API payload without posting")
	fs.Parse(args)

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: gh code-review post <PR> -f <review.json>")
	}
	prNum, err := strconv.Atoi(fs.Arg(0))
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", fs.Arg(0))
	}
	if *file == "" {
		return fmt.Errorf("missing required flag: -f <review.json>")
	}

	rev, err := loadReview(*file)
	if err != nil {
		return err
	}

	client, err := ghclient.New()
	if err != nil {
		return err
	}
	pr, err := client.GetPR(prNum)
	if err != nil {
		return err
	}

	opts := validator.Options{
		MinComments:  *minComments,
		Strict:       *strict,
		ChangedFiles: pr.ChangedFiles,
	}
	res := validator.Validate(rev, opts)
	printValidationResult(res)
	if !res.OK() {
		os.Exit(1)
	}

	payload := render.Build(rev)

	if *dryRun {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(payload)
	}

	resp, err := client.PostReview(prNum, payload)
	if err != nil {
		return err
	}
	fmt.Printf("Review posted: %s\n", resp.HTMLURL)
	return nil
}

func loadReview(path string) (*schema.Review, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return schema.Decode(data)
}

func printValidationResult(res *validator.Result) {
	for _, w := range res.Warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	for _, e := range res.Errors {
		fmt.Fprintln(os.Stderr, "error:", e)
	}
	if res.OK() {
		fmt.Fprintln(os.Stderr, "validation passed")
	}
}
