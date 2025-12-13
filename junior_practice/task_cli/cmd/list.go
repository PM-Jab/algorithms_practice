package cmd

import "github.com/spf13/cobra"

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long:  `Display all tasks in your to-do list.`,
	Run: func(cmd *cobra.Command, args []string) {
		tasks := loadTasks()
		if len(tasks) == 0 {
			println("No tasks found.")
			return
		}
		for i, task := range tasks {
			status := " "
			if task.Done {
				status = "x"
			}
			println(i+1, "[", status, "]", task.Description)
		}
	},
}
