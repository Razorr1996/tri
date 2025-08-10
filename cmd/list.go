package cmd

import (
	"fmt"
	"log"

	"github.com/Razorr1996/tri/todo"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List todo items",
	Long:  `List will show list of saved todo items`,
	Run:   listRun,
}

func listRun(_ *cobra.Command, _ []string) {
	items, err := todo.ReadItems(todo.JsonFile)

	if err != nil {
		log.Printf("%v\n", err)
	}

	fmt.Println(items)
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
