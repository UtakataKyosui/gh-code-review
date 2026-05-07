package ghclient

import (
	"fmt"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

type Client struct {
	rest  *api.RESTClient
	owner string
	repo  string
}

func New() (*Client, error) {
	rest, err := api.DefaultRESTClient()
	if err != nil {
		return nil, fmt.Errorf("gh auth error: %w\nRun: gh auth login", err)
	}
	repo, err := repository.Current()
	if err != nil {
		return nil, fmt.Errorf("could not determine repository; set GH_REPO=owner/repo or run from a git repo: %w", err)
	}
	return &Client{rest: rest, owner: repo.Owner, repo: repo.Name}, nil
}

func (c *Client) repoPath(path string) string {
	return fmt.Sprintf("repos/%s/%s/%s", c.owner, c.repo, path)
}

func (c *Client) RepoOwner() string { return c.owner }
func (c *Client) RepoName() string  { return c.repo }
