package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/Razorr1996/tri/todo"
	"github.com/spf13/viper"

	"github.com/spf13/cobra"
)

var priority int

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add items...",
	Short: "Add a new todo",
	Long:  `Add will create a new todo item to the list`,
	Run:   addRun,
	ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		var comps []cobra.Completion

		if len(args) == 0 {
			comps = cobra.AppendActiveHelp(nil, "You must at least one todo item")
		} else {
			comps = cobra.AppendActiveHelp(nil, "You can add as many todo items as you want")
		}

		return comps, cobra.ShellCompDirectiveNoFileComp
	},
}

func addRun(_ *cobra.Command, args []string) {
	items, err := todo.ReadItems(viper.GetString("datafile"))
	if err != nil && !os.IsNotExist(err) {
		log.Printf("%v\n", err)
	}

	for _, x := range args {
		item := todo.Item{Text: x}
		item.SetPriority(priority)
		items = append(items, item)
	}

	if err := todo.SaveItems(viper.GetString("datafile"), items); err != nil {
		fmt.Errorf("%v\n", err)
	}
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().IntVarP(&priority, "priority", "p", 2, "Priority:1,2,3")
}
