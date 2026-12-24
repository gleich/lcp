package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"go.mattglei.ch/lcp/internal/secrets"
	"go.mattglei.ch/timber"
)

var huhTheme = huh.ThemeFunc(func(isDark bool) *huh.Styles {
	grey := lipgloss.Color("8")
	styles := huh.ThemeBase(isDark)
	styles.Focused.Description = styles.Focused.Description.Foreground(grey)
	styles.Blurred.Description = styles.Blurred.Description.Foreground(grey)
	return styles
})

func help() {
	fmt.Println("new    - make a new token")
	fmt.Println("list   - list all tokens")
	fmt.Println("delete - delete a given token")
}

func main() {
	timber.Timezone(time.Local)
	timber.TimeFormat("Jan 2 3:04:05pm")
	secrets.Load()

	if slices.ContainsFunc(
		os.Args,
		func(arg string) bool { return strings.Contains(arg, "help") },
	) || len(os.Args) < 2 {
		help()
		return
	}

	switch os.Args[1] {
	case "new":
		newToken()
	case "list":
		list()
	case "delete":
		delete()
	default:
		help()
	}
}
