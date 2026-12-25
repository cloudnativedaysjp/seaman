// Package githubactions は、GitHub の REST API でワークフローを起動し、リポジトリのファイルを読む。
package githubactions

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"golang.org/x/oauth2"
	"golang.org/x/xerrors"
)

const defaultBaseURL = "https://api.github.com"

type Client interface {
	// DispatchWorkflow は workflow_dispatch でワークフローを起動する
	DispatchWorkflow(ctx context.Context, org, repo, workflow, ref string, inputs map[string]string) error
	// GetFileContent は ref の時点のファイルの中身を返す
	GetFileContent(ctx context.Context, org, repo, path, ref string) (string, error)
}

type ClientImpl struct {
	baseURL     string
	tokenSource oauth2.TokenSource
}

func NewClientImpl(token string) Client {
	return NewClientImplWithBaseURL(token, defaultBaseURL)
}

// NewClientImplWithBaseURL はテストで API の向き先を差し替えるために使う
func NewClientImplWithBaseURL(token, baseURL string) *ClientImpl {
	return &ClientImpl{
		baseURL:     baseURL,
		tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}),
	}
}

func (c *ClientImpl) DispatchWorkflow(ctx context.Context, org, repo, workflow, ref string, inputs map[string]string) error {
	body, err := json.Marshal(map[string]any{"ref": ref, "inputs": inputs})
	if err != nil {
		return xerrors.Errorf("%w", err)
	}
	endpoint := fmt.Sprintf("%s/repos/%s/%s/actions/workflows/%s/dispatches",
		c.baseURL, url.PathEscape(org), url.PathEscape(repo), url.PathEscape(workflow))
	resp, err := c.do(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return xerrors.Errorf("%w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusNoContent {
		b, _ := io.ReadAll(resp.Body)
		return xerrors.Errorf("failed to dispatch workflow %s/%s/%s: status=%d, body=%s",
			org, repo, workflow, resp.StatusCode, string(b))
	}
	return nil
}

func (c *ClientImpl) GetFileContent(ctx context.Context, org, repo, path, ref string) (string, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/contents/%s?ref=%s",
		c.baseURL, url.PathEscape(org), url.PathEscape(repo), path, url.QueryEscape(ref))
	resp, err := c.do(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", xerrors.Errorf("%w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", xerrors.Errorf("%w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", xerrors.Errorf("failed to get %s/%s/%s: status=%d, body=%s",
			org, repo, path, resp.StatusCode, string(b))
	}
	var content struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := json.Unmarshal(b, &content); err != nil {
		return "", xerrors.Errorf("%w", err)
	}
	if content.Encoding != "base64" {
		return "", xerrors.Errorf("unexpected encoding: %s", content.Encoding)
	}
	decoded, err := base64.StdEncoding.DecodeString(content.Content)
	if err != nil {
		return "", xerrors.Errorf("%w", err)
	}
	return string(decoded), nil
}

func (c *ClientImpl) do(ctx context.Context, method, endpoint string, body []byte) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, xerrors.Errorf("%w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := oauth2.NewClient(ctx, c.tokenSource).Do(req)
	if err != nil {
		return nil, xerrors.Errorf("%w", err)
	}
	return resp, nil
}
