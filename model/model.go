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
	task := Task{
		ID:          1,
		Title:       "TestTask1",
		Description: "This task is for test",
		Priority:    "LOW",
		Status:      "BACKLOG",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	Tasks = append(Tasks, task)

	return &Tasks
}
