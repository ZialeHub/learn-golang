package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ZialeHub/learn-golang/todo-cli/todo"
)

func main() {
	flagList := flag.Bool("list", false, "List all current tasks")
	flagAdd := flag.Bool("add", false, "Add a new task (require `-name` and `-desc flags`)")
	flagCompleteId := flag.Int("complete", -1, "Mark as DONE a task by ID")
	flagRemoveId := flag.Int("remove", -1, "Remove a task by ID")
	flagName := flag.String("name", "", "Name for the new task (ignored if `-add` not set)")
	flagDesc := flag.String("desc", "", "Description for the new task (ignored if `-add` not set)")

	flag.Parse()

	actionFlags := 0
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "list", "add", "complete", "remove":
			actionFlags += 1
		case "name", "desc":
			if !*flagAdd {
				fmt.Fprintf(os.Stderr, "Flag `-%s` can only be used with `-add`\n", f.Name)
				os.Exit(1)
			}
		}
	})
	if actionFlags != 1 {
		fmt.Fprintln(os.Stderr, "One action must be used at a time: `-list`, `-add`, `-complete`, `-remove`")
		os.Exit(1)
	}

	if *flagList {
		if err := todo.ListTasks(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	if *flagCompleteId >= 0 {
		fmt.Println("Completed task:", *flagCompleteId)
		if err := todo.CompleteTask(*flagCompleteId); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	if *flagRemoveId >= 0 {
		fmt.Println("Remove task:", *flagRemoveId)
		if err := todo.RemoveTask(*flagRemoveId); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	if *flagAdd {
		fmt.Printf("Add new task with name=\"%s\" and desc=\"%s\"\n", *flagName, *flagDesc)
		if err := todo.AddTask(*flagName, *flagDesc); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

	}
}
