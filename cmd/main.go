package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"math/rand"
	"time"
)

type TodoItem struct {
	ID int
	Title string
	Completed bool
}

var todos []TodoItem

func main() {
	var option int

	for {
		Menu()
		fmt.Print("Select an option: ")
		fmt.Scanln(&option)

		switch option {
		case 1:
			AddNewTodoItem()

		case 2:
			ListTodoItems()

		case 3:
			var id int
			fmt.Print("Enter the ID of the todo item to mark as completed: ")
			fmt.Scanln(&id)
			MarkTodoItemCompleted(id)

		case 4:
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid option. Please try again.")
		}

		fmt.Println() 
	}
}

func AddNewTodoItem() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter the title of the todo item: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)
	newItem := AddTodoItem(title)
	fmt.Printf("Added new todo item: %+v\n ", newItem)
}

func ListTodoItems() {
	fmt.Println("Listing all todo items:")

	if len(todos) == 0 {
		fmt.Println("No todo items found.")
		return
	}

	for _, todo := range todos {
		status := "❌"
		if todo.Completed {
			status = "✅"
		}

		fmt.Printf("[%d] %s - %s\n", todo.ID, todo.Title, status)
	}
}

func MarkTodoItemCompleted(id int) {
	for i, todo := range todos {
		if todo.ID == id {
			todos[i].Completed = true
			fmt.Println("Todo item marked as completed!")
			return
		}
	}

	fmt.Println("Todo item not found.")
}

func AddTodoItem(title string) TodoItem {
	item := TodoItem{
		ID:        generateRandomID(),
		Title:     title,
		Completed: false,
	}

	todos = append(todos, item)
	return item
}

func Menu() {
	fmt.Printf("Hello, Todo List Terminal!\n")
	fmt.Printf("1 - Add a new todo item\n")
	fmt.Printf("2 - List all todo items\n")
	fmt.Printf("3 - Mark a todo item as completed\n")
	fmt.Printf("4 - Exit\n")
}

func generateRandomID() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(1000000) // 0 até 999999
}