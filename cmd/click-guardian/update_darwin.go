package main

import (
	"fmt"
	"os"
	"strconv"

	"click-guardian/internal/update"
)

// runUpdateHelper installs an update if this program was started for that. See
// update.RunHelper.
func runUpdateHelper(args []string) bool {
	if len(args) < 3 || args[0] != update.Finish {
		return false
	}
	window, err := strconv.Atoi(args[1])
	if err == nil {
		err = update.RunHelper(window, args[2])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}
