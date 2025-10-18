package main

func main() {

	//Initialize an empty Todos slice to hold our to-do items
	todos := Todos{}

	//Create a new storage instance for saving/loading todos to/from a JSON file
	storage := NewStorage[Todos]("todos.json")

	//Load any exisiting todos from the JSON file into memory
	//If the file doesn't exist yet, this simple does nothing
	storage.Load(&todos)

	//Parse command-line args (flags) eg: --add, --del
	cmdFlags := NewCmdFlags()

	//Execute the command provide by the user
	cmdFlags.Execute(&todos)

	//save the updated list of todos back to the JSON file to ensure persistence btwn sessions
	storage.Save(todos)
}
