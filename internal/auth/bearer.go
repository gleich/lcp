package auth

import (
	"net/http"
	"strings"

	"github.com/rs/zerolog"
	"go.mattglei.ch/lcp/internal/storage/tokens"
	"go.mattglei.ch/lcp/internal/util"
)

func IsAuthorized(
	logger *zerolog.Logger,
	w http.ResponseWriter,
	r *http.Request,
) bool {
	token := r.Header.Get("authorization")
	authorized, err := tokens.Valid(strings.TrimPrefix(token, "Bearer "))
	if err != nil {
		util.InternalServerError(w, err, logger, "unable to validate token")
		return false
	}
	if !authorized {
		http.Error(w, "invalid bearer auth token", http.StatusUnauthorized)
	}
	return authorized
}
