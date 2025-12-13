package cmd

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"
)

type Task struct {
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

var addCmd = &cobra.Command{
	Use:   "add [task description]",
	Short: "Add a new task to the to-do list",
	Long:  `Add a new task to your to-do list with a description.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		description := args[0]
		tasks := loadTasks()
		newTask := Task{Description: description, Done: false}
		tasks = append(tasks, newTask)
		saveTasks(tasks)
	},
}

// load tasks from json file
func loadTasks() []Task {
	file, err := os.Open("tasks.json")
	if os.IsNotExist(err) {
		return []Task{}
	} else if err != nil {
		panic(err)
	}
	defer file.Close()

	var tasks []Task
	json.NewDecoder(file).Decode(&tasks)
	return tasks
}

// save tasks to json file
func saveTasks(tasks []Task) {
	file, err := os.Create("tasks.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	json.NewEncoder(file).Encode(tasks)
}
