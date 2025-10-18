package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// CmdFlags holds all possible command-line options the user can pass
type CmdFlags struct {
	Add    string //--add "Title of task"
	Del    int    // --del 2 (delte todo by index)
	Edit   string //--edit "2: New title"
	Toggle int    // --toggle 1 (toggle completed state)
	List   bool   //  --list(shows all todos)
}

// NewCmdFlags initializes and parses all CLI flags
func NewCmdFlags() *CmdFlags {
	//Create an empty CmdFlags instance
	cf := CmdFlags{}

	//Define each supported command-line flag with:
	//variable reference, flag name, default value, and description

	flag.StringVar(&cf.Add, "add", "", "Add a neew todo - specify title")
	flag.StringVar(&cf.Edit, "edit", "", "Edit a todo by index and specify a new title. Format: id:new_title")
	flag.IntVar(&cf.Del, "del", -1, "Specify todo by index to delete")
	flag.IntVar(&cf.Toggle, "toggle", -1, "Specify todo buy index to toggle completion(true/false)")
	flag.BoolVar(&cf.List, "list", false, "List all todos")

	//Pase the flags from the command line
	flag.Parse()

	//Return a pointer to the populated CmdFlags
	return &cf
}

// Execute performs the appropriate action based on provided flags
func (cf *CmdFlags) Execute(todos *Todos) {
	//Determine which flag was passed and call the right Todods method
	switch {
	//If user passed --list, print the todos table
	case cf.List:
		todos.print()
	//If user passed --add "Title", add a new todo
	case cf.Add != "":
		todos.add(cf.Add)
	//If user passed --edit "index:new_title"
	case cf.Edit != "":
		//Split the input into index and new title
		parts := strings.SplitN(cf.Edit, ":", 2)
		if len(parts) != 2 {
			fmt.Println("Error: Invalid format for edit.Please use index:new_title")
			os.Exit(1)
		}
		//Convert index string to integer
		index, err := strconv.Atoi(parts[0])
		if err != nil {
			fmt.Println("Error: Invalid index for edit")
			os.Exit(1)
		}
		//Perform edit action on the todo
		todos.edit(index, parts[1])

		//If user passed -- toggle index
	case cf.Toggle != -1:
		todos.toggle(cf.Toggle)

		//If user passed --del index
	case cf.Del != -1:
		todos.delete(cf.Del)

		//If no valid falg was passed
	default:
		fmt.Println("Invalid command -use --list, --add, --edit, -toggle, or --del")
	}
}
