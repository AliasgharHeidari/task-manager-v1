package main

import (
	"cmd/main.go/model"
	"cmd/main.go/services"
	"fmt"
)

//var Tasks []model.Task

func main() {
	//seed task for test
	Tasks := model.SeedTask()
	fmt.Println("seed task compeleted")
	fmt.Println("Task Manager")

	for {
		var (
			Title       string
			Description string
			Priority    string
			input       int
		)

		fmt.Println("=====Choose New the operation=====")
		fmt.Println("1.Create Task")
		fmt.Println("2.Find Task By ID")
		fmt.Println("3.Delete Task By ID")
		fmt.Println("4.List All Tasks")
		fmt.Println("5.Update Task By ID")
		fmt.Println("====================================")
		fmt.Print("input: ")
		fmt.Scanln(&input)

		switch input {
		case 1:
			fmt.Println("Create Task selected")
			fmt.Println("enter title:")
			fmt.Scanln(&Title)
			fmt.Println("enter description:")
			fmt.Scanln(&Description)
			fmt.Println("enter prority: (Low - Medium - High)")
			fmt.Scanln(&Priority)

			err := services.CreateTask(Tasks, Title, Description, Priority)
			if err != nil {
				fmt.Println(err.Error())
				break
			}
			fmt.Println("task has been created successfully")
			continue

		case 2:
			var InputID int
			fmt.Println("Get task by ID")
			fmt.Println("enter task ID:")
			fmt.Scanln(&InputID)

			found := false
			for _, t := range *Tasks {

				if t.ID == InputID {
					fmt.Println("===Task Found====")
					fmt.Printf("ID:          %d\n", t.ID)
					fmt.Printf("Title:       %s\n", t.Title)
					fmt.Printf("Description: %s\n", t.Description)
					fmt.Printf("Priority:    %s\n", t.Priority)
					fmt.Printf("Status:      %s\n", t.Status)
					fmt.Println("========================")
					found = true
					break
				}
				if !found {
					fmt.Println("task not found")
				}
			}

		case 3:
			var input int
			fmt.Println("Task Delition")
			fmt.Println("enter task ID to delete")
			fmt.Scanln(&input)

			err := services.DeleteTask(Tasks, input)
			if err != nil {
				fmt.Println(err.Error())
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

		case 5:

			var (
				NewTitle       string
				NewDescription string
				NewStatus      string
				InputID        int
			)
			fmt.Println("Update Task")
			fmt.Println("leave any field empty so it remains unchanged")
			fmt.Println("enter task ID:")
			fmt.Scanln(&InputID)

			fmt.Println("enter new title:")
			fmt.Scanln(&NewTitle)
			fmt.Println("enter new description:")
			fmt.Scanln(&NewDescription)
			fmt.Println("enter new status:")
			fmt.Scanln(&NewStatus)

			err := services.UpdateTask(Tasks, InputID, NewTitle, NewDescription, NewStatus)
			if err != nil {
				fmt.Println(err.Error())
			}

		case 6:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("invalid input")
			continue
		}
	}

}
