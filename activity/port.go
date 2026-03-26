package activity

import "github-activity/domain"

type Repository interface {
	FetchUserEvents(username string) ([]domain.Event, error)
}

type Service interface {
	GetUserActivity(username string) ([]string, error)
}
