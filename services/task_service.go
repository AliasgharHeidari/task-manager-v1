package services

import (
	"cmd/main.go/model"
	"cmd/main.go/storage"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var StatusOrder = map[string]int{
	"BACKLOG":     1,
	"IN_PROGRESS": 2,
	"REVIEW":      3,
	"DONE":        4,
}

// Validate priority
func IsValidPriority(priority string) bool {
	switch strings.ToUpper(strings.TrimSpace(priority)) {
	case "LOW", "MEDIUM", "HIGH":
		return true
	default:
		return false
	}
}

// Validate status transition
func IsValidStatusTransition(oldStatus, newStatus string) bool {
	oldNumber, oldExists := StatusOrder[oldStatus]
	newNumber, newExists := StatusOrder[newStatus]

	if !oldExists || !newExists {
		return false
	}

	return newNumber-oldNumber == 1
}

// Create Task
func CreateTask(tasks *[]model.Task, title string, description string, priority string) error {
	if title == "" || description == "" || priority == "" {
		return errors.New("invalid or empty input")
	}

	priority = strings.ToUpper(strings.TrimSpace(priority))

	if !IsValidPriority(priority) {
		return errors.New("invalid priority: choose LOW, MEDIUM or HIGH")
	}

	task := model.Task{
		ID:          len(*tasks) + 1,
		Title:       title,
		Description: description,
		Priority:    priority,
		Status:      "BACKLOG",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	*tasks = append(*tasks, task)

	fmt.Println("ID:", task.ID)
	fmt.Println("Title:", task.Title)
	fmt.Println("Description:", task.Description)
	fmt.Println("Priority:", task.Priority)

	err := storage.SaveTask(*tasks)
	if err != nil {
		return err
	}

	return nil
}

// Delete Task
func DeleteTask(tasks *[]model.Task, id int) error {
	for i, task := range *tasks {
		if task.ID == id {
			*tasks = append((*tasks)[:i], (*tasks)[i+1:]...)
			fmt.Println("Task deleted successfully")
			err := storage.SaveTask(*tasks)
			if err != nil {
				return err
			}
			return nil
		}
	}

	return errors.New("task not found")
}

// Update Task
func UpdateTask(
	tasks *[]model.Task,
	id int,
	title string,
	description string,
	priority string,
	status string,
) ([]model.Task, error) {

	for i, task := range *tasks {
		if task.ID == id {

			if task.Status == "DONE" {
				return nil, errors.New("task status is DONE and can not be modified")
			}

			if title == "" {
				title = task.Title
			}

			if description == "" {
				description = task.Description
			}

			// Validate priority
			if priority == "" {
				priority = task.Priority
			} else {
				priority = strings.ToUpper(strings.TrimSpace(priority))

				if !IsValidPriority(priority) {
					return nil, errors.New("invalid priority: choose LOW, MEDIUM or HIGH")
				}
			}

			// Validate status
			if status == "" {
				status = task.Status
			} else {
				status = strings.ToUpper(strings.TrimSpace(status))

				if !IsValidStatusTransition(task.Status, status) {
					return nil, errors.New("invalid status transition")
				}
			}

			(*tasks)[i].Title = title
			(*tasks)[i].Description = description
			(*tasks)[i].Priority = priority
			(*tasks)[i].Status = status
			(*tasks)[i].UpdatedAt = time.Now()

			fmt.Println("Task updated successfully")

			return *tasks, nil
		}
	}

	return nil, errors.New("task not found")
}

// Fiter task by status
func FilterTasksByStatus(tasks *[]model.Task, status string) ([]model.Task, int, error) {
	status = strings.ToUpper(strings.TrimSpace(status))

	if _, exists := StatusOrder[status]; !exists {
		return nil, 0, errors.New("invalid status")
	}

	var filteredTasks []model.Task

	var counter int = 0
	for _, task := range *tasks {
		if task.Status == status {
			filteredTasks = append(filteredTasks, task)
			counter++
		}
	}

	return filteredTasks, counter, nil
}

// Filter tasks by priority
func FilterTasksByPriority(tasks *[]model.Task, priority string) ([]model.Task, error) {

	// Normalize input
	priority = strings.ToUpper(strings.TrimSpace(priority))

	// Validate priority
	if !IsValidPriority(priority) {
		return nil, errors.New("invalid priority: choose LOW, MEDIUM or HIGH")
	}

	var filteredTasks []model.Task

	// Find matching tasks
	for _, task := range *tasks {
		if task.Priority == priority {
			filteredTasks = append(filteredTasks, task)
		}
	}

	return filteredTasks, nil
}

// Search Task By Title
func SearchByTitle(tasks *[]model.Task, title string) (*[]model.Task, error) {
	if title == "" {
		return nil, errors.New("input can not be empty")
	}

	var filteredTasksTitle []model.Task

	for _, task := range *tasks {
		if task.Title == title {
			filteredTasksTitle = append(filteredTasksTitle, task)
		}

	}

	return &filteredTasksTitle, nil

}

// Sort tasks by creation date
func SortTasksByCreatedAt(tasks *[]model.Task, newestFirst bool) []model.Task {

	sortedTasks := make([]model.Task, len(*tasks))
	copy(sortedTasks, *tasks)

	sort.Slice(sortedTasks, func(i, j int) bool {

		if newestFirst {
			return sortedTasks[i].CreatedAt.After(sortedTasks[j].CreatedAt)
		}

		return sortedTasks[i].CreatedAt.Before(sortedTasks[j].CreatedAt)
	})

	return sortedTasks
}
