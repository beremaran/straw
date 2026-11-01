package control

import (
	"errors"
	"testing"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func TestDeploymentAuthenticatorAllowsAnonymousLocalRequests(t *testing.T) {
	t.Parallel()

	identity, err := NewDeploymentAuthenticator("").Authenticate("")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if identity.APIKeyID != deploymentIdentityID || identity.DeploymentID != config.DefaultDeploymentID {
		t.Fatalf("identity = %+v, want deployment identity", identity)
	}
}

func TestDeploymentAuthenticatorChecksConfiguredBearerToken(t *testing.T) {
	t.Parallel()

	auth := NewDeploymentAuthenticator("secret")
	for _, header := range []string{"", "Bearer wrong", "Bearer much-longer-than-secret"} {
		_, err := auth.Authenticate(header)
		if !errors.Is(err, ErrAuthFailure) {
			t.Fatalf("Authenticate(%q) error = %v, want ErrAuthFailure", header, err)
		}
	}

	identity, err := auth.Authenticate("Bearer secret")
	if err != nil {
		t.Fatalf("correct token error = %v", err)
	}
	if identity.APIKeyID != deploymentIdentityID {
		t.Fatalf("identity = %+v, want deployment identity", identity)
	}
}

func TestAdminAuthenticatorRequiresConfiguredTokenAndPreservesIdentity(t *testing.T) {
	t.Parallel()

	_, err := NewAdminAuthenticator("")
	if !errors.Is(err, errAdminTokenRequired) {
		t.Fatalf("empty admin token error = %v, want errAdminTokenRequired", err)
	}
	_, err = NewAdminAuthenticator(" \t ")
	if !errors.Is(err, errAdminTokenRequired) {
		t.Fatalf("blank admin token error = %v, want errAdminTokenRequired", err)
	}

	auth, err := NewAdminAuthenticator("admin-secret")
	if err != nil {
		t.Fatal(err)
	}
	identity, err := auth.Authenticate("Bearer admin-secret")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if identity.APIKeyID != adminIdentityID || identity.DeploymentID != config.DefaultDeploymentID {
		t.Fatalf("identity = %+v, want admin deployment identity", identity)
	}
}

func TestAdminAuthenticatorChecksBearerToken(t *testing.T) {
	t.Parallel()

	auth, err := NewAdminAuthenticator("admin-secret")
	if err != nil {
		t.Fatal(err)
	}
	_, err = auth.Authenticate("Bearer wrong")
	if !errors.Is(err, ErrAuthFailure) {
		t.Fatalf("wrong token error = %v, want ErrAuthFailure", err)
	}
}
