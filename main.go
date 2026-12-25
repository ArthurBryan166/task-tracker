package main

import (
	"log"
	"os"
)

func main(){
	
	args := os.Args

	switch args[1]{
	case "add":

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