package cmd

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"

	"github.com/Razorr1996/tri/todo"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// doneCmd represents the done command
var doneCmd = &cobra.Command{
	Use:     "done itemId",
	Aliases: []string{"do"},
	Short:   "Mark Item as Done",
	Run:     doneRun,
}

func doneRun(_ *cobra.Command, args []string) {
	if len(args) != 1 {
		log.Fatalln(errors.New("itemId is required"))
	}

	i, err := strconv.Atoi(args[0])
	if err != nil {
		log.Fatalln(args[0], "is not a valid label\n", err)
	}

	items, err := todo.ReadItems(viper.GetString("datafile"))
	if err != nil {
		log.Fatalln(fmt.Errorf("error reading items: %w", err))
	}

	if i > 0 && i <= len(items) {
		items[i-1].Done = true
		fmt.Printf("%q %v\n", items[i-1].Text, "marked done")

		sort.Sort(todo.ByPriority(items))
		err := todo.SaveItems(viper.GetString("datafile"), items)
		if err != nil {
			cobra.CheckErr(err)
		}
	} else {
		fmt.Println(i, "doesn't match any item")
	}
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
