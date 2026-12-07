package control

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"strings"
)

const deploymentIdentityID = "deployment"

type ScopeType string

const ScopeDeployment ScopeType = "deployment"

type Identity struct {
	APIKeyID  string
	ScopeType ScopeType
}

var ErrAuthFailure = errors.New("auth failure")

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

func NewDeploymentAuthenticator(token string) *Authenticator {
	return newAuthenticator(token, Identity{
		APIKeyID:  deploymentIdentityID,
		ScopeType: ScopeDeployment,
	})
}

func (a *Authenticator) Authenticate(authorizationHeader string) (Identity, error) {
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
