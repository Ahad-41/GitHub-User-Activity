package activity

import (
	"fmt"
	"github-activity/util"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetUserActivity(username string) ([]string, error) {
	events, err := s.repo.FetchUserEvents(username)
	if err != nil {
		return nil, err
	}

	var activity []string
	for _, event := range events {
		repoName := event.Repo.Name
		if repoName == "" {
			repoName = "unknown repository"
		}

		var line string
		switch event.Type {
		case "PushEvent":
			size := event.Payload.Size
			if size == 0 {
				size = len(event.Payload.Commits)
			}
			if size > 0 {
				line = fmt.Sprintf("- Pushed %d commit(s) to %s", size, repoName)
			} else {
				line = fmt.Sprintf("- Pushed to %s", repoName)
			}
		case "IssuesEvent":
			line = fmt.Sprintf("- %s an issue in %s", util.Capitalize(event.Payload.Action), repoName)
		case "WatchEvent":
			line = fmt.Sprintf("- Starred %s", repoName)
		case "CreateEvent":
			refType := event.Payload.RefType
			if refType == "" {
				refType = "event"
			}
			line = fmt.Sprintf("- Created a new %s in %s", refType, repoName)
		case "ForkEvent":
			line = fmt.Sprintf("- Forked %s", repoName)
		case "DeleteEvent":
			refType := event.Payload.RefType
			if refType == "" {
				refType = "event"
			}
			line = fmt.Sprintf("- Deleted a %s in %s", refType, repoName)
		case "IssueCommentEvent":
			line = fmt.Sprintf("- %s an issue comment in %s", util.Capitalize(event.Payload.Action), repoName)
		case "PullRequestEvent":
			line = fmt.Sprintf("- %s a pull request in %s", util.Capitalize(event.Payload.Action), repoName)
		case "PullRequestReviewEvent":
			line = fmt.Sprintf("- %s a pull request review in %s", util.Capitalize(event.Payload.Action), repoName)
		case "ReleaseEvent":
			line = fmt.Sprintf("- %s a release in %s", util.Capitalize(event.Payload.Action), repoName)
		case "PublicEvent":
			line = fmt.Sprintf("- Made repository %s public", repoName)
		default:
			line = fmt.Sprintf("- %s in %s", event.Type, repoName)
		}
		activity = append(activity, line)
	}

	return activity, nil
}
