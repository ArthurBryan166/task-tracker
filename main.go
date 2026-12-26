package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/ArthurBryan166/task-tracker/internal/models"
	"github.com/ArthurBryan166/task-tracker/internal/services"
)

func main(){
	file, err := os.ReadFile("tasks.json")
	if err != nil{
		log.Fatalln(err)
	}

	var tasks []models.Task

	if len(file) == 0{
		tasks = []models.Task{}
	} else {
		err = json.Unmarshal(file, &tasks)
		if err != nil{
			log.Fatalln(err)
		}
	}

	args := os.Args

	if len(args) < 2{
		log.Fatalln("err: low arguments")
	}

	switch args[1]{
	case "add":
		if len(args) < 3{
			log.Fatalln("err: low arguments in add")
		}
		if len(args) > 3{
			log.Fatalln("err: many arguments in add")
		}

		var newTask models.Task

		newTask.Add(os.Args[2], services.LastID(tasks)+1)
		tasks = append(tasks, newTask)

		fmt.Printf("task added sucessfully (ID: %d)", newTask.ID)
	case "update":
		if len(args) < 4{
			log.Fatalln("err: low arguments in update")
		}
		if len(args) > 4{
			log.Fatalln("err: many arguments in update")
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil{
			log.Fatalln(err)
		}

		newDescription := os.Args[3]

		tasks[id-1].Update(newDescription)
	case "delete":
		if len(args) < 3{
			log.Fatalln("err: low arguments in delete")
		}
		if len(args) > 3{
			log.Fatalln("err: many arguments in delete")
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil{
			log.Fatalln(err)
		}

		services.Delete(tasks, id)
	case "mark-in-progress":
		if len(args) < 3{
			log.Fatalln("err: low arguments in mark-in-progress")
		}
		if len(args) > 3{
			log.Fatalln("err: many arguments in mark-in-progress")
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil{
			log.Fatalln(err)
		}

		tasks[id-1].MarkInProgress()
	case "mark-done":
		if len(args) < 3{
			log.Fatalln("err: low arguments in mark-done")
		}
		if len(args) > 3{
			log.Fatalln("err: many arguments in mark-done")
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil{
			log.Fatalln(err)
		}

		tasks[id-1].MarkDone()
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