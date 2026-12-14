
package services

import (
	"testing"
	"time"

	"cmd/main.go/model"
)

func TestIsValidPriority(t *testing.T) {
	tests := []struct {
		name     string
		priority string
		want     bool
	}{
		{"Valid LOW", "LOW", true},
		{"Valid MEDIUM", "MEDIUM", true},
		{"Valid HIGH", "HIGH", true},
		{"Lowercase", "low", true},
		{"Invalid priority", "URGENT", false},
		{"Empty priority", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidPriority(tt.priority)

			if got != tt.want {
				t.Errorf("IsValidPriority(%q) = %v, want %v",
					tt.priority, got, tt.want)
			}
		})
	}
}

func TestIsValidStatusTransition(t *testing.T) {
	tests := []struct {
		oldStatus string
		newStatus string
		want      bool
	}{
		{"BACKLOG", "IN_PROGRESS", true},
		{"IN_PROGRESS", "REVIEW", true},
		{"REVIEW", "DONE", true},
		{"BACKLOG", "DONE", false},
		{"DONE", "BACKLOG", false},
		{"INVALID", "DONE", false},
	}

	for _, tt := range tests {
		t.Run(tt.oldStatus+"_"+tt.newStatus, func(t *testing.T) {
			got := IsValidStatusTransition(tt.oldStatus, tt.newStatus)

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateTask(t *testing.T) {
	tasks := []model.Task{
		{
			ID:          1,
			Title:       "Learn Go",
			Description: "Learn basics",
			Priority:    "LOW",
			Status:      "BACKLOG",
			CreatedAt:   time.Now(),
		},
	}

	updated, err := UpdateTask(
		&tasks,
		1,
		"Learn Go Advanced",
		"",
		"HIGH",
		"IN_PROGRESS",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if updated[0].Title != "Learn Go Advanced" {
		t.Errorf("Title = %q, want %q",
			updated[0].Title, "Learn Go Advanced")
	}

	if updated[0].Description != "Learn basics" {
		t.Errorf("Description was not preserved")
	}

	if updated[0].Priority != "HIGH" {
		t.Errorf("Priority = %q, want HIGH", updated[0].Priority)
	}

	if updated[0].Status != "IN_PROGRESS" {
		t.Errorf("Status = %q, want IN_PROGRESS", updated[0].Status)
	}
}

func TestUpdateTaskNotFound(t *testing.T) {
	tasks := []model.Task{}

	_, err := UpdateTask(&tasks, 99, "Test", "Test", "LOW", "")

	if err == nil {
		t.Fatal("expected error for non-existing task")
	}
}

func TestFilterTasksByStatus(t *testing.T) {
	tasks := []model.Task{
		{ID: 1, Status: "BACKLOG"},
		{ID: 2, Status: "DONE"},
		{ID: 3, Status: "BACKLOG"},
	}

	filtered, count, err := FilterTasksByStatus(&tasks, "BACKLOG")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}

	if len(filtered) != 2 {
		t.Errorf("len(filtered) = %d, want 2", len(filtered))
	}
}

func TestFilterTasksByPriority(t *testing.T) {
	tasks := []model.Task{
		{ID: 1, Priority: "LOW"},
		{ID: 2, Priority: "HIGH"},
		{ID: 3, Priority: "HIGH"},
	}

	filtered, err := FilterTasksByPriority(&tasks, "HIGH")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filtered) != 2 {
		t.Errorf("len(filtered) = %d, want 2", len(filtered))
	}
}

func TestSearchByTitle(t *testing.T) {
	tasks := []model.Task{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Build API"},
		{ID: 3, Title: "Learn Go"},
	}

	found, err := SearchByTitle(&tasks, "Learn Go")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(*found) != 2 {
		t.Errorf("found %d tasks, want 2", len(*found))
	}
}

func TestSortTasksByCreatedAt(t *testing.T) {
	now := time.Now()

	tasks := []model.Task{
		{ID: 1, CreatedAt: now.Add(-2 * time.Hour)},
		{ID: 2, CreatedAt: now},
		{ID: 3, CreatedAt: now.Add(-1 * time.Hour)},
	}

	sorted := SortTasksByCreatedAt(&tasks, true)

	expected := []int{2, 3, 1}

	for i, wantID := range expected {
		if sorted[i].ID != wantID {
			t.Errorf("position %d: got ID %d, want ID %d",
				i, sorted[i].ID, wantID)
		}
	}

	// Original slice should remain unchanged.
	if tasks[0].ID != 1 {
		t.Error("SortTasksByCreatedAt modified the original slice")
	}
}
