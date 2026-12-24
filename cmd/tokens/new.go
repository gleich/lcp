package main

import (
	"errors"
	"strings"

	"charm.land/huh/v2"
	"go.mattglei.ch/lcp/internal/storage/tokens"
	"go.mattglei.ch/timber"
)

func newToken() {
	var name string
	err := huh.NewInput().
		Title("Name").
		Description("e.g. 'website'").
		Value(&name).
		Validate(func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New("name cannot be empty")
			}
			if s != strings.ToLower(s) {
				return errors.New("name must be lowercase")
			}
			return nil
		}).
		WithTheme(huhTheme).
		Run()
	if err != nil {
		timber.Fatal(err, "failed to get token name")
	}

	token, err := tokens.New(name)
	if err != nil {
		timber.Fatal(err, "failed to create new token")
	}

	timber.Done("created token")
	timber.Info("name:", name)
	timber.Info("value:", token)
}
