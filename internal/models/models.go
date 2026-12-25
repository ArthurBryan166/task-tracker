package models

import "time"

type Task struct{
	ID 			int
	Description string
	Status 		string
	CreatedAt	time.Time
	UpdatedAt	time.Time
}

func (t *Task) Add(description string){
	// falta o ID
	t.Description = description
	t.Status = "todo"
	t.CreatedAt = time.Now()
	// t.CreatedAt.Format("02/01/2006 15:04")
	t.UpdatedAt = time.Now()
}

func (t *Task) Update(newDescription string){
	t.Description = newDescription
	t.UpdatedAt = time.Now()
}

