package main

import (
	"go.mattglei.ch/lcp/internal/storage/tokens"
	"go.mattglei.ch/timber"
)

func list() {
	saved, err := tokens.List()
	if err != nil {
		timber.Fatal(err, "failed to list tokens")
	}

	for hash, name := range saved {
		timber.Info(name, hash[:8])
	}
}
