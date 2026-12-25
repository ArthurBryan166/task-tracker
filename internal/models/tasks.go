package models

import (
	"time"
)

type Task struct{
	ID 			int
	Description string
	Status 		string
	CreatedAt	time.Time
	UpdatedAt	time.Time
}

func (t *Task) Add(description string, id int){
	t.ID = id
	t.Description = description
	t.Status = "todo"
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
}

func (t *Task) Update(newDescription string){
	t.Description = newDescription
	t.UpdatedAt = time.Now()
}

func (t *Task) MarkInProgress(){
	t.Status = "in-progress"
}

func (t *Task) MarkDone(){
	t.Status = "done"
}

func (t Task) CreatedAtFormat() string{
	return t.CreatedAt.Format("02/01/2006 15:04")
}

func (t Task) UpdatedAtFormat() string{
	return t.UpdatedAt.Format("02/01/2006 15:04")
}