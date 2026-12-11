package storage

import (
	"cmd/main.go/model"
	"encoding/json"
	"os"
)

const FilePath = "data/tasks.json"

func LoadData() (*[]model.Task, error) {
	data, err := os.ReadFile(FilePath)
	if err != nil {
		return nil, err
	}

	var tasks []model.Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return &tasks, nil

}

func SaveTask(tasks []model.Task) error {
	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		return err
	}

	err = os.MkdirAll("data", 0755)
	if err != nil {
		return err
	}

	return os.WriteFile(FilePath, data, 0644)
}
