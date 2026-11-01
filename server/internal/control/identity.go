package control

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const deploymentIdentityID = "deployment"

// Identity is the deployment identity attached to an accepted request.
type Identity struct {
	APIKeyID     string
	DeploymentID string
}

// ErrAuthFailure indicates a missing or incorrect deployment token.
var ErrAuthFailure = errors.New("auth failure")

// Authenticator checks the optional deployment-wide bearer token.
type Authenticator struct {
	token string
}

// NewDeploymentAuthenticator creates a deployment authenticator. An empty
// token allows requests, which is intended for loopback-only local use.
func NewDeploymentAuthenticator(token string) *Authenticator {
	return &Authenticator{token: token}
}

// Authenticate checks the request and returns the single deployment identity.
func (a *Authenticator) Authenticate(_ context.Context, authorizationHeader string) (Identity, error) {
	if a == nil {
		return Identity{}, ErrAuthFailure
	}

	if a.token != "" {
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authorizationHeader, bearerPrefix) {
			return Identity{}, ErrAuthFailure
		}

		provided := strings.TrimPrefix(authorizationHeader, bearerPrefix)
		if len(provided) != len(a.token) || subtle.ConstantTimeCompare([]byte(provided), []byte(a.token)) != 1 {
			return Identity{}, ErrAuthFailure
		}
	}

	return Identity{
		APIKeyID:     deploymentIdentityID,
		DeploymentID: config.DefaultDeploymentID,
	}, nil
}
