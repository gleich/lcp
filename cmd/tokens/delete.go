package main

import (
	"cmp"
	"fmt"
	"slices"

	"charm.land/huh/v2"
	"go.mattglei.ch/lcp/internal/storage/tokens"
	"go.mattglei.ch/timber"
)

func delete() {
	saved, err := tokens.List()
	if err != nil {
		timber.Fatal(err, "failed to list tokens")
	}
	if len(saved) == 0 {
		timber.Info("no tokens to delete")
		return
	}

	options := []huh.Option[string]{}
	for hash, name := range saved {
		options = append(options, huh.NewOption(fmt.Sprintf("%s (%s)", name, hash[:8]), hash))
	}
	slices.SortFunc(options, func(a, b huh.Option[string]) int {
		return cmp.Compare(a.Key, b.Key)
	})

	var hash string
	err = huh.NewSelect[string]().
		Title("Token to delete").
		Options(options...).
		Value(&hash).
		WithTheme(huhTheme).
		Run()
	if err != nil {
		timber.Fatal(err, "failed to select token")
	}

	var confirmed bool
	err = huh.NewConfirm().
		Title(fmt.Sprintf("Delete %s?", saved[hash])).
		Description("anything using this token will lose access").
		Value(&confirmed).
		WithTheme(huhTheme).
		Run()
	if err != nil {
		timber.Fatal(err, "failed to confirm deletion")
	}
	if !confirmed {
		timber.Info("token not deleted")
		return
	}

	err = tokens.Delete(hash)
	if err != nil {
		timber.Fatal(err, "failed to delete token")
	}
	timber.Done("deleted token", saved[hash])
}
