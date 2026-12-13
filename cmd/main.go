package main

import (
	//"cmd/main.go/model"
	"cmd/main.go/services"
	"cmd/main.go/storage"
	"fmt"
)

func main() {

	// Seed task for test
	// Update: seed disbled but not removed.
	//Tasks := model.SeedTask()

	Tasks, err := storage.LoadData()
	if err != nil {
		fmt.Println("Warning: can not load data, error:",err.Error())
	}

	fmt.Println("Seed task completed")
	fmt.Println("Task Manager")

	for {
		var input int

		fmt.Println()
		fmt.Println("===== Choose New Operation =====")
		fmt.Println("1. Create Task")
		fmt.Println("2. Find Task By ID")
		fmt.Println("3. Delete Task By ID")
		fmt.Println("4. List All Tasks")
		fmt.Println("5. Update Task By ID")
		fmt.Println("6. Filter by status")
		fmt.Println("7. Filter by priority")
		fmt.Println("8. Search By Title")
		fmt.Println("9. List (Sort By Creation Date)")
		fmt.Println("10. Exit")
		fmt.Println("================================")
		fmt.Print("input: ")

		fmt.Scanln(&input)

		switch input {

		// CREATE TASK
		case 1:
			var (
				Title       string
				Description string
				Priority    string
			)

			fmt.Println("Create Task")

			fmt.Println("enter title:")
			fmt.Scanln(&Title)

			fmt.Println("enter description:")
			fmt.Scanln(&Description)

			fmt.Println("enter priority (LOW / MEDIUM / HIGH):")
			fmt.Scanln(&Priority)

			err := services.CreateTask(
				Tasks,
				Title,
				Description,
				Priority,
			)

			if err != nil {
				fmt.Println(err.Error())
				break
			}

			fmt.Println("Task created successfully")

		// FIND TASK
		case 2:
			var InputID int

			fmt.Println("Find Task By ID")
			fmt.Println("enter task ID:")
			fmt.Scanln(&InputID)

			found := false

			for _, t := range *Tasks {
				if t.ID == InputID {
					fmt.Println("=== Task Found ===")
					fmt.Printf("ID:          %d\n", t.ID)
					fmt.Printf("Title:       %s\n", t.Title)
					fmt.Printf("Description: %s\n", t.Description)
					fmt.Printf("Priority:    %s\n", t.Priority)
					fmt.Printf("Status:      %s\n", t.Status)
					fmt.Println("==================")

					found = true
					break
				}
			}

			if !found {
				fmt.Println("Task not found")
			}

		// DELETE TASK
		case 3:
			var InputID int

			fmt.Println("Delete Task")
			fmt.Println("enter task ID:")
			fmt.Scanln(&InputID)

			err := services.DeleteTask(Tasks, InputID)

			if err != nil {
				fmt.Println(err.Error())
			}

		// LIST ALL TASKS
		case 4:
			fmt.Println("List All Tasks")

			if len(*Tasks) == 0 {
				fmt.Println("No tasks available")
				break
			}

			for _, t := range *Tasks {
				fmt.Println("========================")
				fmt.Printf("ID:          %d\n", t.ID)
				fmt.Printf("Title:       %s\n", t.Title)
				fmt.Printf("Description: %s\n", t.Description)
				fmt.Printf("Priority:    %s\n", t.Priority)
				fmt.Printf("Status:      %s\n", t.Status)
				fmt.Println("========================")
			}

		// UPDATE TASK
		case 5:
			var (
				NewTitle       string
				NewDescription string
				NewPriority    string
				NewStatus      string
				InputID        int
			)

			fmt.Println("Update Task")
			fmt.Println("Leave any field empty to keep its current value")

			fmt.Println("enter task ID:")
			fmt.Scanln(&InputID)

			fmt.Println("enter new title:")
			fmt.Scanln(&NewTitle)

			fmt.Println("enter new description:")
			fmt.Scanln(&NewDescription)

			fmt.Println("enter new priority (LOW / MEDIUM / HIGH):")
			fmt.Scanln(&NewPriority)

			fmt.Println("enter new status:")
			fmt.Println("BACKLOG -> IN_PROGRESS -> REVIEW -> DONE")
			fmt.Scanln(&NewStatus)

			updatedTasks, err := services.UpdateTask(
				Tasks,
				InputID,
				NewTitle,
				NewDescription,
				NewPriority,
				NewStatus,
			)

			if err != nil {
				fmt.Println(err.Error())
			}

			err = storage.SaveTask(updatedTasks)
			if err != nil {
				fmt.Println(err.Error())
			}

			//Fiter By Status
		case 6:
			var status string

			fmt.Println("Filter Tasks By Status")
			fmt.Println("Available statuses:")
			fmt.Println("BACKLOG")
			fmt.Println("IN_PROGRESS")
			fmt.Println("REVIEW")
			fmt.Println("DONE")

			fmt.Print("Enter status: ")
			fmt.Scanln(&status)

			filteredTasks, number, err := services.FilterTasksByStatus(Tasks, status)

			if err != nil {
				fmt.Println(err.Error())
				break
			}

			if len(filteredTasks) == 0 {
				fmt.Println("No tasks found with this status")
				break
			}

			fmt.Println("found tasks:", number)

			for _, t := range filteredTasks {
				fmt.Println("========================")
				fmt.Printf("ID:          %d\n", t.ID)
				fmt.Printf("Title:       %s\n", t.Title)
				fmt.Printf("Description: %s\n", t.Description)
				fmt.Printf("Priority:    %s\n", t.Priority)
				fmt.Printf("Status:      %s\n", t.Status)
				fmt.Println("========================")
			}

			// Filter By Priority
		case 7:
			var priority string

			fmt.Println("Filter Tasks By Priority")
			fmt.Println("Available priorities:")
			fmt.Println("LOW")
			fmt.Println("MEDIUM")
			fmt.Println("HIGH")

			fmt.Print("Enter priority: ")
			fmt.Scanln(&priority)

			filteredTasks, err := services.FilterTasksByPriority(Tasks, priority)

			if err != nil {
				fmt.Println(err.Error())
				break
			}

			if len(filteredTasks) == 0 {
				fmt.Println("No tasks found with this priority")
				break
			}

			for _, t := range filteredTasks {
				fmt.Println("========================")
				fmt.Printf("ID:          %d\n", t.ID)
				fmt.Printf("Title:       %s\n", t.Title)
				fmt.Printf("Description: %s\n", t.Description)
				fmt.Printf("Priority:    %s\n", t.Priority)
				fmt.Printf("Status:      %s\n", t.Status)
				fmt.Println("========================")
			}
			// Search By Title
		case 8:
			var title string
			fmt.Println("Search Task By Title")
			fmt.Print("Enter Task Title:")
			fmt.Scanln(&title)

			TitleFiltered, err := services.SearchByTitle(Tasks, title)
			if err != nil {
				fmt.Println(err.Error())
				break
			}
			fmt.Println("========================")
			fmt.Println("Search results:")
			for _, t := range *TitleFiltered {
				fmt.Println("========================")
				fmt.Printf("ID:          %d\n", t.ID)
				fmt.Printf("Title:       %s\n", t.Title)
				fmt.Printf("Description: %s\n", t.Description)
				fmt.Printf("Priority:    %s\n", t.Priority)
				fmt.Printf("Status:      %s\n", t.Status)
				fmt.Println("========================")
			}
			// Sort By Creation Date
		// SORT BY CREATION DATE
		case 9:
			var choice int

			fmt.Println("Sort Tasks By Creation Date")
			fmt.Println("1. Newest first")
			fmt.Println("2. Oldest first")
			fmt.Print("Enter choice: ")

			fmt.Scanln(&choice)

			var newestFirst bool

			switch choice {
			case 1:
				newestFirst = true
			case 2:
				newestFirst = false
			default:
				fmt.Println("Invalid choice")
				break
			}

			sortedTasks := services.SortTasksByCreatedAt(Tasks, newestFirst)

			for _, t := range sortedTasks {
				fmt.Println("========================")
				fmt.Printf("ID:          %d\n", t.ID)
				fmt.Printf("Title:       %s\n", t.Title)
				fmt.Printf("Description: %s\n", t.Description)
				fmt.Printf("Priority:    %s\n", t.Priority)
				fmt.Printf("Status:      %s\n", t.Status)
				fmt.Printf("Created At:  %s\n", t.CreatedAt.Format("2006-01-02 15:04:05"))
				fmt.Println("========================")
			}

		// EXIT
		case 10:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid input")
		}
	}
}
