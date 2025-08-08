/*
Copyright © 2025 Artem Basalaev <basa62.1996@gmail.com>
*/
package cmd

import (
	"fmt"
	"github.com/Razorr1996/tri/todo"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new todo",
	Long:  `Add will create a new todo item to the list`,
	Run:   addRun,
}

func addRun(_ *cobra.Command, args []string) {
	var items []todo.Item
	for _, x := range args {
		items = append(items, todo.Item{Text: x})
	}
	err := todo.SaveItems("/Users/abasalaev/.tridos.json", items)
	if err != nil {
		fmt.Errorf("%v\n", err)
	}
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
