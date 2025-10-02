package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var listcmd = &cobra.Command{
	Use:   "list",
	Short: "List All tasks",
	Long:  "Display all tasks with their status (Pending OR Done).",
	Run: func(cmd *cobra.Command, args []string) {
		tasks := loadTasks()
		if len(tasks) == 0 {
			fmt.Println("No Tasks Found")
			return
		}
		for i, task := range tasks {
			status := "Pending"
			if task.Done {
				status = "Done"
			}
			fmt.Printf("%d. %s [%s]\n", i+1, task.Desc, status)
		}
	},
}
