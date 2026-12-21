package main

import (
	"testing"

	"github.com/beremaran/straw/server/internal/config"
	"github.com/beremaran/straw/server/internal/control"
)

func TestNewControlAuthenticatorFailsClosedWithoutDeploymentToken(t *testing.T) {
	t.Setenv("STRAW_AUTH_TOKEN", "")
	if _, err := newControlAuthenticator(config.DefaultControl()); err == nil {
		t.Fatal("newControlAuthenticator() succeeded without STRAW_AUTH_TOKEN")
	}
}

func TestNewControlAuthenticatorRequiresAdminTokenWhenAdminEnabled(t *testing.T) {
	cfg := config.DefaultControl()
	cfg.RuntimeAdmin.Enabled = true
	t.Setenv("STRAW_AUTH_TOKEN", "deployment-secret")
	t.Setenv("STRAW_ADMIN_TOKEN", "")
	if _, err := newControlAuthenticator(cfg); err == nil {
		t.Fatal("newControlAuthenticator() succeeded without admin token")
	}

	t.Setenv("STRAW_ADMIN_TOKEN", "admin-secret")
	auth, err := newControlAuthenticator(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := auth.AuthenticateScoped("Bearer admin-secret", control.ScopeAdmin); err != nil {
		t.Fatalf("admin token rejected: %v", err)
	}
	if _, err := auth.AuthenticateScoped("Bearer admin-secret", control.ScopeDeployment); err == nil {
		t.Fatal("admin token accepted for deployment scope")
	}
}
