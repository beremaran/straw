package control

import "testing"

func TestConstructorsRejectMissingRequiredDependencies(t *testing.T) {
	_, err := NewDefaultRequestDispatcher(RequestDispatcherOptions{})
	if err == nil {
		t.Fatal("dispatcher accepted missing dependencies")
	}
	_, err = NewRequestHandler(1, 1, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("request handler accepted missing authentication and pipeline dependencies")
	}
	_, err = NewProxyHandler(1, nil, nil, nil)
	if err == nil {
		t.Fatal("proxy handler accepted missing authentication and dispatchers")
	}
	_, err = NewReceiptHandler(nil, nil)
	if err == nil {
		t.Fatal("receipt handler accepted missing service and authentication")
	}
	_, err = NewAdminService(nil, nil, nil, nil, nil)
	if err == nil {
		t.Fatal("admin service accepted missing dependencies")
	}
}

func TestHandlerConstructorsRejectMissingAuthentication(t *testing.T) {
	dispatcher := &receiptDispatcherStub{}
	_, err := NewRequestHandler(1, 1, nil, dispatcher, NewConfigCache(adminTestSnapshot()), nil)
	if err == nil {
		t.Fatal("request handler accepted missing authentication")
	}

	proxy := &proxyDispatcherStub{}
	_, err = NewProxyHandler(1, nil, proxy, proxy)
	if err == nil {
		t.Fatal("proxy handler accepted missing authentication")
	}
}

func TestAdminAuthenticatorRejectsNilReceiver(t *testing.T) {
	var auth *AdminAuthenticator
	if auth.Authorize(t.Context(), "Bearer secret") {
		t.Fatal("nil admin authenticator authorized a request")
	}
}
