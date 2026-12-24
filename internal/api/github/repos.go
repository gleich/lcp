package github

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"syscall"
	"time"

	"github.com/shurcooL/githubv4"
	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/pkg/lcp"
)

type pinnedItemsQuery struct {
	Viewer struct {
		PinnedItems struct {
			Nodes []struct {
				Repository struct {
					Name  githubv4.String
					Owner struct {
						Login githubv4.String
					}
					PrimaryLanguage struct {
						Name  githubv4.String
						Color githubv4.String
					}
					Description githubv4.String
					UpdatedAt   githubv4.DateTime
					PushedAt    githubv4.DateTime
					IsPrivate   githubv4.Boolean
					ID          githubv4.ID
					URL         githubv4.URI
				} `graphql:"... on Repository"`
			}
		} `graphql:"pinnedItems(first: 6, types: REPOSITORY)"`
	}
}

func fetchPinnedRepos() ([]lcp.GitHubRepository, error) {
	var (
		client = githubClient()
		start  = time.Now()
		query  pinnedItemsQuery
	)
	err := client.Query(context.Background(), &query, nil)
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		logger.Warn().Msg("connection timed out for getting pinned repos")
		return []lcp.GitHubRepository{}, api.ErrWarning
	}
	if err != nil && (errors.Is(err, syscall.ECONNRESET) ||
		strings.Contains(err.Error(), "connection reset by peer")) {
		logger.Warn().Msg("connection reset by peer while getting pinned repos")
		return []lcp.GitHubRepository{}, api.ErrWarning
	}
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "non-200 OK status code") {
			if strings.Contains(errMsg, "500 Internal Server Error body") {
				logger.Warn().Msg("500 internal server error")
				return []lcp.GitHubRepository{}, api.ErrWarning
			}
			if strings.Contains(errMsg, "502 Bad Gateway body") {
				logger.Warn().Msg("502 bad gateway")
				return []lcp.GitHubRepository{}, api.ErrWarning
			}
			if strings.Contains(errMsg, "503 Service Unavailable body") {
				logger.Warn().Msg("503 service unavailable")
				return []lcp.GitHubRepository{}, api.ErrWarning
			}
		}
		return nil, fmt.Errorf("querying github's graphql API: %w", err)
	}
	logger.Info().Dur("duration", time.Since(start)).Msg("made request")

	var repositories []lcp.GitHubRepository
	for _, node := range query.Viewer.PinnedItems.Nodes {
		updatedAt := node.Repository.UpdatedAt.Time
		if node.Repository.PushedAt.After(updatedAt) {
			updatedAt = node.Repository.PushedAt.Time
		}
		repositories = append(repositories, lcp.GitHubRepository{
			Name:          string(node.Repository.Name),
			Owner:         string(node.Repository.Owner.Login),
			Language:      string(node.Repository.PrimaryLanguage.Name),
			LanguageColor: string(node.Repository.PrimaryLanguage.Color),
			Description:   string(node.Repository.Description),
			UpdatedAt:     updatedAt,
			ID:            fmt.Sprint(node.Repository.ID),
			URL:           node.Repository.URL.String(),
		})
	}
	return repositories, nil
}
