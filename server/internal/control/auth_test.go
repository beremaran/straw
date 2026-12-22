package control

import (
	"encoding/base64"
	"errors"
	"testing"
)

func mustDeploymentAuthenticator(t *testing.T, token string) *Authenticator {
	t.Helper()
	auth, err := NewDeploymentAuthenticator(token)
	if err != nil {
		t.Fatal(err)
	}
	return auth
}

func mustAdminAuthenticator(t *testing.T, token string) *Authenticator {
	t.Helper()
	auth, err := NewAdminAuthenticator(token)
	if err != nil {
		t.Fatal(err)
	}
	return auth
}

func TestDeploymentAuthenticatorRequiresConfiguredToken(t *testing.T) {
	t.Parallel()

	for _, token := range []string{"", " \t "} {
		_, err := NewDeploymentAuthenticator(token)
		if !errors.Is(err, errDeploymentTokenRequired) {
			t.Fatalf("NewDeploymentAuthenticator(%q) error = %v, want errDeploymentTokenRequired", token, err)
		}
	}
}

func TestDeploymentAuthenticatorRejectsAnonymousAndWrongToken(t *testing.T) {
	t.Parallel()

	auth := mustDeploymentAuthenticator(t, "secret")
	for _, header := range []string{"", "Bearer wrong", "Bearer much-longer-than-secret", "secret"} {
		_, err := auth.Authenticate(header)
		if !errors.Is(err, ErrAuthFailure) {
			t.Fatalf("Authenticate(%q) error = %v, want ErrAuthFailure", header, err)
		}
	}

	identity, err := auth.Authenticate("Bearer secret")
	if err != nil {
		t.Fatalf("correct token error = %v", err)
	}
	if identity.APIKeyID != deploymentIdentityID || identity.ScopeType != ScopeDeployment {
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

	auth := mustAdminAuthenticator(t, "admin-secret")
	identity, err := auth.Authenticate("Bearer admin-secret")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if identity.APIKeyID != adminIdentityID || identity.ScopeType != ScopeAdmin {
		t.Fatalf("identity = %+v, want admin identity", identity)
	}
	_, err = auth.Authenticate("Bearer wrong")
	if !errors.Is(err, ErrAuthFailure) {
		t.Fatalf("wrong token error = %v, want ErrAuthFailure", err)
	}
}

func TestCombinedAuthenticatorEnforcesScope(t *testing.T) {
	t.Parallel()

	auth, err := NewDeploymentAndAdminAuthenticator("deployment-secret", "admin-secret")
	if err != nil {
		t.Fatal(err)
	}

	identity, err := auth.AuthenticateScoped("Bearer deployment-secret", ScopeDeployment)
	if err != nil || identity.APIKeyID != deploymentIdentityID {
		t.Fatalf("deployment scope: identity=%+v err=%v", identity, err)
	}
	identity, err = auth.AuthenticateScoped("Bearer admin-secret", ScopeAdmin)
	if err != nil || identity.APIKeyID != adminIdentityID {
		t.Fatalf("admin scope: identity=%+v err=%v", identity, err)
	}

	for _, tc := range []struct {
		header string
		scope  ScopeType
	}{
		{"Bearer admin-secret", ScopeDeployment},
		{"Bearer deployment-secret", ScopeAdmin},
		{"Bearer unknown", ScopeDeployment},
		{"", ScopeAdmin},
	} {
		_, err := auth.AuthenticateScoped(tc.header, tc.scope)
		if !errors.Is(err, ErrAuthFailure) {
			t.Fatalf("AuthenticateScoped(%q, %q) error = %v, want ErrAuthFailure", tc.header, tc.scope, err)
		}
	}

	if _, err := NewDeploymentAndAdminAuthenticator("", "admin-secret"); !errors.Is(err, errDeploymentTokenRequired) {
		t.Fatalf("empty deployment token error = %v, want errDeploymentTokenRequired", err)
	}
	if _, err := NewDeploymentAndAdminAuthenticator("deployment-secret", ""); !errors.Is(err, errAdminTokenRequired) {
		t.Fatalf("empty admin token error = %v, want errAdminTokenRequired", err)
	}
	if _, err := NewDeploymentAndAdminAuthenticator("same", "same"); !errors.Is(err, errCredentialDuplicate) {
		t.Fatalf("duplicate token error = %v, want errCredentialDuplicate", err)
	}
	if _, err := NewAuthenticator(); !errors.Is(err, errAuthenticatorEmpty) {
		t.Fatalf("empty credential set error = %v, want errAuthenticatorEmpty", err)
	}
	if _, err := NewAuthenticator(Credential{ID: "x", Scope: "unknown", Token: "secret"}); !errors.Is(err, errCredentialInvalid) {
		t.Fatalf("unknown scope error = %v, want errCredentialInvalid", err)
	}
}

func basicProxyHeader(username, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))
}

func TestProxyAuthenticatorAcceptsBearerAndBasicDeploymentCredentials(t *testing.T) {
	t.Parallel()

	auth, err := NewDeploymentAndAdminAuthenticator("deployment-secret", "admin-secret")
	if err != nil {
		t.Fatal(err)
	}

	for _, header := range []string{
		"Bearer deployment-secret",
		basicProxyHeader("anyuser", "deployment-secret"),
		basicProxyHeader("admin", "deployment-secret"),
	} {
		identity, err := auth.AuthenticateProxy(header)
		if err != nil || identity.APIKeyID != deploymentIdentityID || identity.ScopeType != ScopeDeployment {
			t.Fatalf("AuthenticateProxy(%q) = %+v, %v; want deployment identity", header, identity, err)
		}
	}

	for _, header := range []string{
		"Bearer admin-secret",
		basicProxyHeader("admin", "admin-secret"),
		basicProxyHeader("anyuser", "wrong"),
		basicProxyHeader("anyuser", ""),
		"Basic " + base64.StdEncoding.EncodeToString([]byte("nocolon")),
		"Basic !!!",
		"basic " + base64.StdEncoding.EncodeToString([]byte("anyuser:deployment-secret")),
		"",
	} {
		if _, err := auth.AuthenticateProxy(header); !errors.Is(err, ErrAuthFailure) {
			t.Fatalf("AuthenticateProxy(%q) error = %v, want ErrAuthFailure", header, err)
		}
	}

	if _, err := auth.AuthenticateScoped(basicProxyHeader("anyuser", "deployment-secret"), ScopeDeployment); !errors.Is(err, ErrAuthFailure) {
		t.Fatalf("AuthenticateScoped(Basic) error = %v, want ErrAuthFailure", err)
	}
	if _, err := auth.Authenticate(basicProxyHeader("anyuser", "deployment-secret")); !errors.Is(err, ErrAuthFailure) {
		t.Fatalf("Authenticate(Basic) error = %v, want ErrAuthFailure", err)
	}
}

func TestProxyAuthenticatorBasicSplitsAtFirstColon(t *testing.T) {
	t.Parallel()

	auth := mustDeploymentAuthenticator(t, "p:a:ss")
	identity, err := auth.AuthenticateProxy(basicProxyHeader("user", "p:a:ss"))
	if err != nil || identity.APIKeyID != deploymentIdentityID {
		t.Fatalf("AuthenticateProxy() = %+v, %v; want deployment identity", identity, err)
	}
}
