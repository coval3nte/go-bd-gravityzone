package main

import (
	"fmt"
	"os"

	"github.com/coval3nte/go-bd-gravityzone/cmd"
	_ "github.com/coval3nte/go-bd-gravityzone/cmd/endpoints"
	_ "github.com/coval3nte/go-bd-gravityzone/cmd/groups"
	_ "github.com/coval3nte/go-bd-gravityzone/cmd/policies"
	_ "github.com/coval3nte/go-bd-gravityzone/cmd/scans"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
