package repo

import (
	"encoding/json"
	"fmt"
	"github-activity/config"
	"github-activity/domain"
	"io"
	"net/http"
)

type githubRepo struct {
	client *http.Client
}

func NewGithubRepo() *githubRepo {
	return &githubRepo{
		client: &http.Client{},
	}
}

func (r *githubRepo) FetchUserEvents(username string) ([]domain.Event, error) {
	url := fmt.Sprintf("%s/users/%s/events", config.BaseURL, username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("User-Agent", config.UserAgent)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error connecting to GitHub API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusNotFound:
			return nil, fmt.Errorf("GitHub user '%s' not found", username)
		case http.StatusForbidden:
			return nil, fmt.Errorf("API rate limit exceeded or access forbidden")
		default:
			return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var events []domain.Event
	err = json.Unmarshal(body, &events)
	if err != nil {
		return nil, fmt.Errorf("error parsing JSON: %w", err)
	}

	return events, nil
}
