package model

import "time"

type Task struct {
	ID          int
	Title       string
	Description string
	Status      string
	Priority    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

var Tasks []Task

func SeedTask() *[]Task {
	now := time.Now()

	Tasks = []Task{
		{
			ID:          1,
			Title:       "Learn-Go-Basics",
			Description: "Learn variables, loops and functions",
			Priority:    "LOW",
			Status:      "BACKLOG",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          2,
			Title:       "Build-CRUD-Application",
			Description: "Implement Create, Read, Update and Delete",
			Priority:    "HIGH",
			Status:      "IN_PROGRESS",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          3,
			Title:       "Learn-Goroutines",
			Description: "Understand concurrency in Go",
			Priority:    "MEDIUM",
			Status:      "BACKLOG",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          4,
			Title:       "Implement-Task-Filtering",
			Description: "Add filtering by task status",
			Priority:    "HIGH",
			Status:      "REVIEW",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          5,
			Title:       "Create-REST-API",
			Description: "Build RESTful endpoints using Go",
			Priority:    "MEDIUM",
			Status:      "IN_PROGRESS",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          6,
			Title:       "Write-Unit-Tests",
			Description: "Test services and business logic",
			Priority:    "HIGH",
			Status:      "DONE",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          7,
			Title:       "Learn-PostgreSQL",
			Description: "Practice SQL queries and database design",
			Priority:    "LOW",
			Status:      "BACKLOG",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          8,
			Title:       "Dockerize-Application",
			Description: "Create Dockerfile and Docker Compose",
			Priority:    "MEDIUM",
			Status:      "REVIEW",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          9,
			Title:       "Deploy-Application",
			Description: "Deploy the application on a Linux VPS",
			Priority:    "HIGH",
			Status:      "DONE",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          10,
			Title:       "Learn-Git-Branching",
			Description: "Practice branches, merges and rebasing",
			Priority:    "LOW",
			Status:      "IN_PROGRESS",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}

	return &Tasks
}
