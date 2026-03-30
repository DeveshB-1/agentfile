package registry

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	apiBase    = "https://api.github.com"
	agentTopic = "agentfile"
)

// Client talks to the GitHub API.
type Client struct {
	token string
	http  *http.Client
}

func NewClient() (*Client, error) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN not set — run: export GITHUB_TOKEN=<your token>")
	}
	return &Client{token: token, http: &http.Client{}}, nil
}

// Me returns the authenticated user's login.
func (c *Client) Me() (string, error) {
	var u struct {
		Login string `json:"login"`
	}
	if err := c.get("/user", &u); err != nil {
		return "", err
	}
	return u.Login, nil
}

// Push publishes an Agentfile to github.com/<user>/<repo>.
// Creates the repo if it doesn't exist, then upserts the Agentfile.
func (c *Client) Push(agentfilePath, repoName, description string) (string, error) {
	user, err := c.Me()
	if err != nil {
		return "", err
	}

	// Create repo if it doesn't exist
	if err := c.ensureRepo(user, repoName, description); err != nil {
		return "", err
	}

	// Tag with agentfile topic
	if err := c.setTopics(user, repoName, []string{agentTopic}); err != nil {
		return "", fmt.Errorf("setting topics: %w", err)
	}

	// Read Agentfile
	data, err := os.ReadFile(agentfilePath)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", agentfilePath, err)
	}

	// Upsert Agentfile in repo
	if err := c.upsertFile(user, repoName, "Agentfile", data, "publish Agentfile"); err != nil {
		return "", fmt.Errorf("uploading Agentfile: %w", err)
	}

	return fmt.Sprintf("https://github.com/%s/%s", user, repoName), nil
}

// Pull downloads the Agentfile from github.com/<handle>/<repo>.
func (c *Client) Pull(handle string) ([]byte, error) {
	parts := strings.SplitN(handle, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid handle %q — use username/agent-name", handle)
	}
	user, repo := parts[0], parts[1]

	var f struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	path := fmt.Sprintf("/repos/%s/%s/contents/Agentfile", user, repo)
	if err := c.get(path, &f); err != nil {
		return nil, fmt.Errorf("fetching Agentfile from %s: %w", handle, err)
	}

	if f.Encoding != "base64" {
		return nil, fmt.Errorf("unexpected encoding: %s", f.Encoding)
	}
	cleaned := strings.ReplaceAll(f.Content, "\n", "")
	return base64.StdEncoding.DecodeString(cleaned)
}

// SearchResult is one hit from the GitHub search API.
type SearchResult struct {
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	URL         string `json:"html_url"`
}

// Search finds agents matching a query via GitHub topic search.
func (c *Client) Search(query string) ([]SearchResult, error) {
	q := url.QueryEscape(fmt.Sprintf("%s topic:%s", query, agentTopic))
	var resp struct {
		Items []SearchResult `json:"items"`
	}
	if err := c.get("/search/repositories?q="+q+"&sort=stars&per_page=10", &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// --- helpers ---

func (c *Client) ensureRepo(user, name, description string) error {
	// Check if it exists
	var existing struct{ FullName string `json:"full_name"` }
	err := c.get(fmt.Sprintf("/repos/%s/%s", user, name), &existing)
	if err == nil {
		return nil // already exists
	}

	body := map[string]interface{}{
		"name":        name,
		"description": description,
		"private":     false,
		"auto_init":   true,
	}
	return c.post("/user/repos", body, nil)
}

func (c *Client) setTopics(user, repo string, topics []string) error {
	body := map[string]interface{}{"names": topics}
	req, err := c.newRequest("PUT",
		fmt.Sprintf("%s/repos/%s/%s/topics", apiBase, user, repo), body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github.mercy-preview+json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) upsertFile(user, repo, path string, content []byte, message string) error {
	// Get current SHA if file exists (needed for updates)
	var existing struct{ SHA string `json:"sha"` }
	type fileResp struct {
		Content struct{ SHA string `json:"sha"` } `json:"content"`
	}
	var fr fileResp
	_ = c.get(fmt.Sprintf("/repos/%s/%s/contents/%s", user, repo, path), &fr)

	body := map[string]interface{}{
		"message": message,
		"content": base64.StdEncoding.EncodeToString(content),
	}
	if fr.Content.SHA != "" {
		body["sha"] = fr.Content.SHA
	}

	return c.put(fmt.Sprintf("/repos/%s/%s/contents/%s", user, repo, path), body, nil)
}

func (c *Client) get(path string, out interface{}) error {
	u := path
	if !strings.HasPrefix(path, "http") {
		u = apiBase + path
	}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	c.setHeaders(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API %s: %s", resp.Status, body)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) post(path string, body, out interface{}) error {
	return c.doJSON("POST", apiBase+path, body, out)
}

func (c *Client) put(path string, body, out interface{}) error {
	return c.doJSON("PUT", apiBase+path, body, out)
}

func (c *Client) doJSON(method, u string, body, out interface{}) error {
	req, err := c.newRequest(method, u, body)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API %s: %s", resp.Status, b)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (c *Client) newRequest(method, u string, body interface{}) (*http.Request, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, r)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)
	return req, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Content-Type", "application/json")
}
