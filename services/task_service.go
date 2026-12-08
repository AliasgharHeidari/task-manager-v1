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



func DeleteTask(tasks *[]model.Task,id int) error {

	for i, task := range *tasks {

		if task.ID == id {

			*tasks = append((*tasks)[:i],(*tasks)[i+1:]...)
			fmt.Println("task deleted successfully")
			return nil
		}
	}
	
	return errors.New("task not found")
}


func UpdateTask(tasks *[]model.Task ,id int, title string, description string, status string) error {	


	for i, task := range *tasks {

		if task.ID == id {
			if title == "" {
				title = task.Title
			}
			if description == "" {
				description = task.Description
			}
			if status == ""{
				status = task.Status
			}

			if task.Status == "DONE" {
				return errors.New("task status is DONE and can not be modified")
			}

			(*tasks)[i].Title = title
			(*tasks)[i].Description = description
			(*tasks)[i].Status = status
			(*tasks)[i].UpdatedAt = time.Now()

			fmt.Println("Task Updated Successfully")
		}
	}

	return nil
}