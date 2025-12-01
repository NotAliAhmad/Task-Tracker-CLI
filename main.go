package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

type task struct {
	ID          uint      `json:"id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdat"`
	UpdatedAt   time.Time `json:"updatedat"`
}

var tasks []task

type Status string

const (
	Pending Status = "PENDING"
	Done    Status = "DONE"
	Todo    Status = "TODO"
)

var lastID uint = 0

func (s *Status) String() string {
	return fmt.Sprintf("%v", *s)
}

func (s *Status) Set(value string) error {

	if value != "TODO" && value != "PENDING" && value != "DONE" {
		return errors.New("invalid status: must be 'TODO', 'PENDING', or 'DONE'")
	} else if value == "" {
		value = string(Todo)
	}
	*s = Status(value)
	return nil
}

func main() {

	// Flags
	var myStatus Status = Todo
	id := flag.Int("id", 0, "Whats the id?")
	description := flag.String("description", "", "What should be the description of the task?")
	flag.Var(&myStatus, "status", "Task status: TODO, PENDING, or DONE")
	command := flag.String("command", "", "What do you want to do?: add, update, delete, mark-pending, mark-done, list, list-done, list-todo, list-pending")

	flag.Parse()

	loadData()

	file, err := os.OpenFile("temp.json", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	switch *command {
	case "add":
		createTask(*description, myStatus, file)
	case "update":
		updateTask(uint(*id), *description, myStatus)
	case "delete":
		deleteTask(uint(*id))
	case "mark-pending":
		updateTaskStatus(uint(*id), "PENDING")
	case "mark-done":
		updateTaskStatus(uint(*id), "DONE")
	case "list":
		listTasks()
	case "list-todo":
		listAllTodoTasks()
	case "list-pending":
		listAllPendingTasks()
	case "list-done":
		listAllDoneTasks()
	}

}

func loadData() {
	// read current data and see if list is greater than 0
	// open file
	myReadFile, err := os.OpenFile("temp.json", os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer myReadFile.Close()

	mybytes, err := io.ReadAll(myReadFile)
	if err != nil {
		panic(err)
	}

	json.Unmarshal(mybytes, &tasks)

	if len(tasks) == 0 {
		fmt.Println("No data to load")
		return
	}
	// get last id
	for i := range tasks {
		if tasks[i].ID > lastID {
			lastID = tasks[i].ID
		}
	}
	fmt.Println("dataloaded")
}

func createTask(description string, status Status, file *os.File) {
	lastID++
	t := task{
		ID:          lastID,
		Description: description,
		Status:      status,
		CreatedAt:   time.Now().Local(),
		UpdatedAt:   time.Now().Local(),
	}

	tasks = append(tasks, t)
	json.NewEncoder(file).Encode(tasks)
	fmt.Printf("Task %d Created!", lastID)
}

func updateTask(id uint, description string, status Status) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = description
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now().Local()
			fmt.Println("update task", tasks)
			break
		}
	}

	myWriteFile, err := os.OpenFile("temp.json", os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer myWriteFile.Close()

	json.NewEncoder(myWriteFile).Encode(tasks)
}

func updateTaskStatus(id uint, status Status) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now().Local()
			fmt.Println("update task", tasks)
			break
		}
	}

	myWriteFile, err := os.OpenFile("temp.json", os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer myWriteFile.Close()

	json.NewEncoder(myWriteFile).Encode(tasks)
}

func listTasks() {
	for i := range tasks {
		fmt.Println(tasks[i])
	}
}

func listAllDoneTasks() {
	for i := range tasks {
		if tasks[i].Status == Done {
			fmt.Println("This task is done: ", tasks[i])
		}
	}
}

func listAllTodoTasks() {
	for i := range tasks {
		if tasks[i].Status == Todo {
			fmt.Println("This is a todo task:\n", tasks[i])
		}
	}
}

func listAllPendingTasks() {

	for i := range tasks {
		if tasks[i].Status == Pending {
			fmt.Println("This task is pending: ", tasks[i])
		}
	}
}

func deleteTask(id uint) {

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			fmt.Println("deleted task", tasks)
			break
		}
	}

	myWriteFile, err := os.OpenFile("temp.json", os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer myWriteFile.Close()

	json.NewEncoder(myWriteFile).Encode(tasks)
}
