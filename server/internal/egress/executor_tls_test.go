package egress

import (
	"crypto/tls"
	"net/http"
	"testing"
)

func TestExecutorTLSConfigVerifiesByDefault(t *testing.T) {
	exec := &Executor{}

	cfg := exec.tlsClientConfig("example.com", []string{"h2", profileHTTP11})
	if cfg.InsecureSkipVerify {
		t.Fatal("tlsClientConfig: InsecureSkipVerify is on by default")
	}
	if cfg.ServerName != "example.com" || len(cfg.NextProtos) != 2 || cfg.NextProtos[0] != "h2" {
		t.Fatalf("tlsClientConfig = %#v, want host example.com and h2 first", cfg)
	}

	if utlsCfg := exec.newUTLSConfig("example.com", nil); utlsCfg.InsecureSkipVerify {
		t.Fatal("newUTLSConfig: InsecureSkipVerify is on by default")
	}
}

func TestExecutorTLSConfigHonorsInsecureFlag(t *testing.T) {
	exec := &Executor{insecureSkipVerify: true}

	if cfg := exec.tlsClientConfig("example.com", nil); !cfg.InsecureSkipVerify {
		t.Fatal("tlsClientConfig: InsecureSkipVerify off with flag set")
	}
	if cfg := exec.newUTLSConfig("example.com", nil); !cfg.InsecureSkipVerify {
		t.Fatal("newUTLSConfig: InsecureSkipVerify off with flag set")
	}
}

func TestSetupTLSClientConfigReplacesPreviousConfig(t *testing.T) {
	tr := &http.Transport{TLSClientConfig: &tls.Config{ServerName: "old.example", InsecureSkipVerify: true}}

	(&Executor{}).setupTLSClientConfig(tr, "example.com")

	if tr.TLSClientConfig.ServerName != "example.com" || tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatalf("setupTLSClientConfig left stale config: %#v", tr.TLSClientConfig)
	}
}
