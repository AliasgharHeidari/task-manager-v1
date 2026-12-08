package main

import (
	"cmd/main.go/model"
	"cmd/main.go/services"
	"fmt"
)

//var Tasks []model.Task

func main() {

	var (
		Title       string
		Description string
		Priority    string
	)

	//seed task for test
	Tasks := model.SeedTask()
	fmt.Println("Task Manager")
	fmt.Println("seed task compeleted")
	fmt.Println("Choose the operation")
	fmt.Println("1.Create Task")
	fmt.Println("2.Find Task By ID")
	fmt.Println("3.Find Task By Title")
	fmt.Println("4.List All Tasks")
	var input int
	fmt.Scanln(&input)

	switch input {
	case 1:
		fmt.Println("Create Task selected")
		fmt.Println("enter title:")
		fmt.Scanln(&Title)
		fmt.Println("enter description:")
		fmt.Scanln(&Description)
		fmt.Println("enter prority: (Low - Meduim - High)")
		fmt.Scanln(&Priority)

		err := services.CreateTask(Tasks, Title, Description, Priority)
		if err != nil {
			fmt.Println(err.Error())
			return
		}

		fmt.Println("task has been created successfully")

	case 2:
		var InputID int
		fmt.Println("Get task by ID")
		fmt.Println("enter task ID:")
		fmt.Scanln(&InputID)

		for _, t := range *Tasks {
			if t.ID == InputID {
				fmt.Println("===Task Found====")
				fmt.Printf("ID:          %d\n", t.ID)
				fmt.Printf("Title:       %s\n", t.Title)
				fmt.Printf("Description: %s\n", t.Description)
				fmt.Printf("Priority:    %s\n", t.Priority)
				fmt.Printf("Status:      %s\n", t.Status)
				fmt.Println("========================")
			} else {
				fmt.Println("=====task not found=====")
			}
		}

	case 4:
		fmt.Println("List Tasks")
		for _, t := range *Tasks {
			fmt.Println("========================")
			fmt.Printf("ID:          %d\n", t.ID)
			fmt.Printf("Title:       %s\n", t.Title)
			fmt.Printf("Description: %s\n", t.Description)
			fmt.Printf("Priority:    %s\n", t.Priority)
			fmt.Printf("Status:      %s\n", t.Status)
			fmt.Println("========================")
		}

	default:
		fmt.Println("invalid input")
		return
	}

}
