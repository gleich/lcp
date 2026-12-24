package github

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/shurcooL/githubv4"
	"go.mattglei.ch/lcp/internal/cache"
	"go.mattglei.ch/lcp/internal/secrets"
	"golang.org/x/oauth2"
)

const cacheInstance = cache.GitHub

var (
	logger       = cacheInstance.Logger()
	githubClient = sync.OnceValue(func() *githubv4.Client {
		tokenSource := oauth2.StaticTokenSource(
			&oauth2.Token{AccessToken: secrets.ENV.GitHubAccessToken},
		)
		httpClient := oauth2.NewClient(context.Background(), tokenSource)
		httpClient.Timeout = 10 * time.Second
		return githubv4.NewClient(httpClient)
	})
)

func Setup(mux *http.ServeMux) {
	pinnedRepos, err := fetchPinnedRepos()
	if err != nil {
		logger.Error().Err(err).Msg("fetching initial pinned repos failed")
	}

	githubCache := cache.New(cacheInstance, pinnedRepos, err == nil)
	githubCache.Endpoints(mux)
	go cache.UpdatePeriodically(githubCache, fetchPinnedRepos, 5*time.Second)
}
