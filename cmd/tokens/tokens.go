package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"go.mattglei.ch/lcp/internal/secrets"
)

func help() {
	fmt.Println("new  - make a new token")
	fmt.Println("list - list all tokens")
}

func main() {
	secrets.Load()
	// rdb := store.RedisClient()

	if slices.ContainsFunc(
		os.Args,
		func(arg string) bool { return strings.Contains(arg, "help") },
	) || len(os.Args) < 2 {
		help()
		return
	}

	switch os.Args[1] {
	case "new":

	default:
		help()
	}

	var name string
	huh.NewText().Title("Name").Value(&name)
}
