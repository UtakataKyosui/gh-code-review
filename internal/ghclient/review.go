package ghclient

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/UtakataKyosui/gh-code-review/internal/render"
)

type ReviewResponse struct {
	ID      int    `json:"id"`
	State   string `json:"state"`
	HTMLURL string `json:"html_url"`
}

// PostReview submits the review to GitHub as a single request with all inline comments.
func (c *Client) PostReview(prNumber int, payload *render.ReviewPayload) (*ReviewResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal review payload: %w", err)
	}
	var resp ReviewResponse
	if err := c.rest.Post(
		c.repoPath(fmt.Sprintf("pulls/%d/reviews", prNumber)),
		bytes.NewReader(body),
		&resp,
	); err != nil {
		return nil, fmt.Errorf("post review to PR #%d: %w", prNumber, err)
	}
	return &resp, nil
}
