package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/ArthurBryan166/task-tracker/internal/models"
	"github.com/ArthurBryan166/task-tracker/internal/services"
)

func main(){
	file, err := os.ReadFile("tasks.json")
	if err != nil{
		log.Fatalln(err)
	}

	var tasks []models.Task

	err = json.Unmarshal(file, &tasks)
	if err != nil{
		log.Fatalln(err)
	}

	args := os.Args

	switch args[1]{
	case "add":
		var newTask models.Task

		newTask.Add(os.Args[2], services.LastID(tasks)+1)
		tasks = append(tasks, newTask)
	case "update":
	case "delete":
	case "mark-in-progress":
	case "mark-done":
	case "list":
		if len(args) == 2{

		} else if len(args) == 3{
			switch args[2]{
			case "done":
			case "todo":
			case "in-progress":
			default:
				log.Fatalf("error: expeted a valide argument, but received %s\n", args[2])
			}
		} else {
			log.Fatalln("error: a many arguments")
		}
	default:
		log.Fatalf("error: expeted a valide argument, but received %s\n", args[1])
	}
}