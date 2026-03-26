package cmd

import (
	"fmt"
	"os"
	"github-activity/activity"
	"github-activity/repo"
)

func Execute() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: github-activity <username>")
		os.Exit(1)
	}

	username := os.Args[1]

	// Dependency Injection
	githubRepo := repo.NewGithubRepo()
	activityService := activity.NewService(githubRepo)

	// Action
	lines, err := activityService.GetUserActivity(username)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if len(lines) == 0 {
		fmt.Println("No recent activity found.")
		return
	}

	for _, line := range lines {
		fmt.Println(line)
	}
}
