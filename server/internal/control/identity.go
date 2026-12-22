package control

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
)

const (
	deploymentIdentityID = "deployment"
	adminIdentityID      = "admin"
)

type ScopeType string

const (
	ScopeDeployment ScopeType = "deployment"
	ScopeAdmin      ScopeType = "admin"
)

type Identity struct {
	APIKeyID  string
	ScopeType ScopeType
}

type Credential struct {
	ID    string
	Scope ScopeType
	Token string
}

var (
	ErrAuthFailure             = errors.New("auth failure")
	errDeploymentTokenRequired = errors.New("request API requires a non-empty deployment token")
	errAdminTokenRequired      = errors.New("runtime administration requires a non-empty admin token")
	errAuthenticatorEmpty      = errors.New("at least one credential is required")
	errCredentialInvalid       = errors.New("credential id, scope, and token are required")
	errCredentialDuplicate     = errors.New("duplicate credential id or token")
)

type credentialEntry struct {
	identity  Identity
	tokenHash [sha256.Size]byte
}

type Authenticator struct {
	credentials []credentialEntry
}

func NewAuthenticator(credentials ...Credential) (*Authenticator, error) {
	if len(credentials) == 0 {
		return nil, errAuthenticatorEmpty
	}

	auth := &Authenticator{}
	seenIDs := make(map[string]struct{}, len(credentials))
	seenTokens := make(map[[sha256.Size]byte]struct{}, len(credentials))

	for _, credential := range credentials {
		if strings.TrimSpace(credential.ID) == "" || strings.TrimSpace(credential.Token) == "" ||
			(credential.Scope != ScopeDeployment && credential.Scope != ScopeAdmin) {
			return nil, errCredentialInvalid
		}
		if _, ok := seenIDs[credential.ID]; ok {
			return nil, errCredentialDuplicate
		}

		hash := sha256.Sum256([]byte(credential.Token))
		if _, ok := seenTokens[hash]; ok {
			return nil, errCredentialDuplicate
		}
		seenIDs[credential.ID] = struct{}{}
		seenTokens[hash] = struct{}{}

		auth.credentials = append(auth.credentials, credentialEntry{
			identity:  Identity{APIKeyID: credential.ID, ScopeType: credential.Scope},
			tokenHash: hash,
		})
	}

	return auth, nil
}

func NewDeploymentAuthenticator(token string) (*Authenticator, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errDeploymentTokenRequired
	}

	return NewAuthenticator(Credential{ID: deploymentIdentityID, Scope: ScopeDeployment, Token: token})
}

func NewAdminAuthenticator(token string) (*Authenticator, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errAdminTokenRequired
	}

	return NewAuthenticator(Credential{ID: adminIdentityID, Scope: ScopeAdmin, Token: token})
}

func NewDeploymentAndAdminAuthenticator(deploymentToken, adminToken string) (*Authenticator, error) {
	if strings.TrimSpace(deploymentToken) == "" {
		return nil, errDeploymentTokenRequired
	}
	if strings.TrimSpace(adminToken) == "" {
		return nil, errAdminTokenRequired
	}

	return NewAuthenticator(
		Credential{ID: deploymentIdentityID, Scope: ScopeDeployment, Token: deploymentToken},
		Credential{ID: adminIdentityID, Scope: ScopeAdmin, Token: adminToken},
	)
}

func (a *Authenticator) Authenticate(authorizationHeader string) (Identity, error) {
	return a.AuthenticateScoped(authorizationHeader, "")
}

func (a *Authenticator) AuthenticateProxy(authorizationHeader string) (Identity, error) {
	const bearerPrefix = "Bearer "
	if strings.HasPrefix(authorizationHeader, bearerPrefix) {
		return a.AuthenticateScoped(authorizationHeader, ScopeDeployment)
	}

	const basicPrefix = "Basic "
	if !strings.HasPrefix(authorizationHeader, basicPrefix) {
		return Identity{}, ErrAuthFailure
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(authorizationHeader, basicPrefix))
	if err != nil {
		return Identity{}, ErrAuthFailure
	}

	_, password, ok := strings.Cut(string(decoded), ":")
	if !ok || password == "" {
		return Identity{}, ErrAuthFailure
	}

	providedHash := sha256.Sum256([]byte(password))
	for _, credential := range a.credentials {
		if credential.identity.ScopeType != ScopeDeployment {
			continue
		}
		if subtle.ConstantTimeCompare(providedHash[:], credential.tokenHash[:]) == 1 {
			return credential.identity, nil
		}
	}

	return Identity{}, ErrAuthFailure
}

func (a *Authenticator) AuthenticateScoped(authorizationHeader string, scope ScopeType) (Identity, error) {
	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authorizationHeader, bearerPrefix) {
		return Identity{}, ErrAuthFailure
	}

	providedHash := sha256.Sum256([]byte(strings.TrimPrefix(authorizationHeader, bearerPrefix)))
	for _, credential := range a.credentials {
		if scope != "" && credential.identity.ScopeType != scope {
			continue
		}
		if subtle.ConstantTimeCompare(providedHash[:], credential.tokenHash[:]) == 1 {
			return credential.identity, nil
		}
	}

	return Identity{}, ErrAuthFailure
}
