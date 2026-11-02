package control

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"strings"
)

const deploymentIdentityID = "deployment"

// ScopeType is retained in the authenticated request context.
type ScopeType string

// ScopeDeployment is the only supported request scope.
const ScopeDeployment ScopeType = "deployment"

// Identity is the authenticated identity attached to an accepted request.
type Identity struct {
	APIKeyID  string
	ScopeType ScopeType
}

// ErrAuthFailure indicates a missing or incorrect bearer token.
var ErrAuthFailure = errors.New("auth failure")

// Authenticator checks a bearer token and returns its configured identity.
type Authenticator struct {
	tokenHash     [sha256.Size]byte
	tokenRequired bool
	identity      Identity
}

func newAuthenticator(token string, identity Identity) *Authenticator {
	auth := &Authenticator{identity: identity}
	if token != "" {
		auth.tokenHash = sha256.Sum256([]byte(token))
		auth.tokenRequired = true
	}

	return auth
}

// NewDeploymentAuthenticator creates a deployment authenticator. An empty
// token allows requests, which is intended for loopback-only local use.
func NewDeploymentAuthenticator(token string) *Authenticator {
	return newAuthenticator(token, Identity{
		APIKeyID:  deploymentIdentityID,
		ScopeType: ScopeDeployment,
	})
}

// Authenticate checks the bearer header and returns the configured identity.
func (a *Authenticator) Authenticate(authorizationHeader string) (Identity, error) {
	if a == nil {
		return Identity{}, ErrAuthFailure
	}

	if a.tokenRequired {
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authorizationHeader, bearerPrefix) {
			return Identity{}, ErrAuthFailure
		}

		provided := strings.TrimPrefix(authorizationHeader, bearerPrefix)

		providedHash := sha256.Sum256([]byte(provided))
		if subtle.ConstantTimeCompare(providedHash[:], a.tokenHash[:]) != 1 {
			return Identity{}, ErrAuthFailure
		}
	}

	return a.identity, nil
}
