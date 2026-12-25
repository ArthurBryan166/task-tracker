package services

import (
	"github.com/ArthurBryan166/task-tracker/internal/models"
)

func OrderIDs(tasks []models.Task){
	for i := range tasks{
		tasks[i].ID = i+1
	}
}

func LastID(tasks []models.Task) int{
	lastID := 0

	for i := range tasks{
		lastID = i+1
	}

	return lastID
}

func Delete(tasks []models.Task, id int) []models.Task{
	newTasks := append(tasks[:id-1], tasks[id:]...)
	OrderIDs(newTasks)

	return newTasks
}

