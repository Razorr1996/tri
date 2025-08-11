package cmd

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/Razorr1996/tri/todo"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	doneOpt bool
	allOpt  bool
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List todo items",
	Long:  `List will show list of saved todo items`,
	Run:   listRun,
	ValidArgsFunction: func(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		return nil, cobra.ShellCompDirectiveNoFileComp
	},
}

func listRun(_ *cobra.Command, _ []string) {
	items, err := todo.ReadItems(viper.GetString("datafile"))

	sort.Sort(todo.ByPriority(items))

	if err != nil {
		cobra.CheckErr(err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	defer func(w *tabwriter.Writer) {
		err := w.Flush()
		if err != nil {
			cobra.CheckErr(err)
		}
	}(w)

	for _, i := range items {
		if allOpt || i.Done == doneOpt {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t\n", i.Label(), i.PrettyDone(), i.PrettyPriority(), i.Text)
		}
	}
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVar(&doneOpt, "done", false, "Show only 'Done' Todos")
	listCmd.Flags().BoolVar(&allOpt, "all", false, "Show all Todos")
}
