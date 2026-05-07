package ghclient

import (
	"fmt"
	"strings"
)

type PRInfo struct {
	ChangedFiles int    `json:"changed_files"`
	Number       int    `json:"number"`
	Title        string `json:"title"`
	User         struct {
		Login string `json:"login"`
	} `json:"user"`
}

type FilePatch struct {
	Filename string `json:"filename"`
	Patch    string `json:"patch"`
}

// GetPR fetches basic PR metadata (changed_files count etc).
func (c *Client) GetPR(number int) (*PRInfo, error) {
	var pr PRInfo
	if err := c.rest.Get(c.repoPath(fmt.Sprintf("pulls/%d", number)), &pr); err != nil {
		return nil, fmt.Errorf("get PR #%d: %w", number, err)
	}
	return &pr, nil
}

// GetFiles returns the list of changed files and their patches for diff-range validation.
func (c *Client) GetFiles(prNumber int) ([]FilePatch, error) {
	var files []FilePatch
	if err := c.rest.Get(c.repoPath(fmt.Sprintf("pulls/%d/files", prNumber)), &files); err != nil {
		return nil, fmt.Errorf("get PR #%d files: %w", prNumber, err)
	}
	return files, nil
}

// BuildDiff assembles a unified-style diff string from per-file patches.
func BuildDiff(files []FilePatch) string {
	var sb strings.Builder
	for _, f := range files {
		if f.Patch == "" {
			continue
		}
		sb.WriteString("diff --git a/")
		sb.WriteString(f.Filename)
		sb.WriteString(" b/")
		sb.WriteString(f.Filename)
		sb.WriteByte('\n')
		sb.WriteString(f.Patch)
		sb.WriteByte('\n')
	}
	return sb.String()
}
