package services

import (
	"cmd/main.go/model"
	"errors"
	"fmt"
	"time"
)

func CreateTask(Tasks *[]model.Task, title string, description string, priority string) error {

	if title == "" || description == "" || priority == "" {
		return errors.New("invalid or empty input")
	}

	task := model.Task{
		ID:          len(*Tasks) + 1,
		Title:       title,
		Description: description,
		Priority:    priority,
		Status:      "BACKLOG",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	*Tasks = append(*Tasks, task)

	fmt.Println("ID:", task.ID)
	fmt.Println("Title:", task.Title)
	fmt.Println("Description:", task.Description)

	return nil
}



func ListTasks() []model.Task{
return nil

}