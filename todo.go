package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/aquasecurity/table"
)

// Todo represent a single todo item
type Todo struct {
	Title       string     //Descreption of the task
	Completed   bool       //Marks completion status
	CreatedAt   time.Time  //Time of completion
	CompletedAt *time.Time //Time of completion(nil if incomplete)
}

// Todos is a slice of Todo structs
type Todos []Todo

// Adds a new todo to the list
func (todos *Todos) add(title string) {
	//create a new todo instance with given title
	todo := Todo{
		Title:       title,
		Completed:   false,
		CompletedAt: nil,
		CreatedAt:   time.Now(),
	}

	//Append the new todo to the slice using pointer dereference
	*todos = append(*todos, todo)
}

// validateIndex checks if the provided index exists in the todo slice
func (todos *Todos) validateIndex(index int) error {
	//if index is out of valid range(negative/ beyond slice length)
	if index < 0 || index >= len(*todos) {
		//create and print an error message
		err := errors.New("invalid index")
		fmt.Println(err.Error())
		return err // return the erro for handling by the caller
	}
	//Return nil if index is valid (no error)
	return nil
}

// delete removes a Todo at the specified index
func (todos *Todos) delete(index int) error {
	//Derefence the pointer to access the actual slice
	t := *todos

	//Validate that the index exists before deleting
	if err := t.validateIndex(index); err != nil {
		return err //stop if invalid index
	}

	//remove the todo by joining elements before and after the index
	*todos = append(t[:index], t[index+1:]...)

	//return nil to indicate successful deletion
	return nil
}

//toggle switches a todo's completion status(complete<>incomplete)

func (todos *Todos) toggle(index int) error {
	//Dereference the pointer to access the underlying slice
	t := (*todos)

	//validate that the provided index exists in the slice
	if err := t.validateIndex(index); err != nil {
		return err //stop if invalid index
	}

	//Get the current completion status of the selected todo
	isCompleted := t[index].Completed

	//if the todo is not yet completed, mark it as done and set a completion timestamp
	if !isCompleted {
		completionTime := time.Now()           //capture the current time
		t[index].CompletedAt = &completionTime //store completion time (using pointer)
	}

	//flip the completion status
	t[index].Completed = !isCompleted

	//return nil to indicate successful toggle
	return nil
}

// edit updates the title of an existing todo item at the given index
func (todos *Todos) edit(index int, title string) error {
	//dereference the pointer to access the underlying Todos slice
	t := *todos

	//validate that the provided index is within valid range
	if err := t.validateIndex(index); err != nil {
		return err //return error if index is invalid
	}

	//update the title of the todo at the specified index
	t[index].Title = title

	//return nil to indicate successful edit
	return nil
}

// prints displays all todos in a formatted table view using the aquasecurity/table package
func (todos *Todos) print() {
	//create a new table that outputs to the console
	table := table.New(os.Stdout)

	//Disable row lines for a cleaner look
	table.SetRowLines(false)

	//define the headers for each column
	table.SetHeaders("#", "Title", "Completed", "Created At", "Completed At")

	//Loop through each todo item with its index
	for index, t := range *todos {
		//Default symbols and fields for incomplete tasks
		completed := "❌"  //cross mark for incomplete
		completedAt := "" //Empty until a completion date exists

		//If the todo is completed, update the display symbols and date
		if t.Completed {
			completed = "✅" //completed task
			if t.CompletedAt != nil {
				//Format completion date to readable string
				completedAt = t.CompletedAt.Format(time.RFC1123)
			}
		}
		//Add a row to the table with all details of the todo
		table.AddRow(
			strconv.Itoa(index),              //convert index index to string
			t.Title,                          //Todo title
			completed,                        //Completion symbol
			t.CreatedAt.Format(time.RFC1123), //Created timestamp
			completedAt,                      //Completed timestamp
		)
	}
	//Render the final formatted table to the terminal
	table.Render()
}
