package config

import "os"

// AuthToken is the single deployment-wide bearer secret (STRAW_AUTH_TOKEN). The
// config file never names the env var: the secret is the only construct that gates
// both the request API and the receipt lifecycle. Control's cmd boundary resolves
// it once per process and applies it to both consumers — a single read that names
// just the secret (only-secret), never a second source.
func AuthToken() string {
	return os.Getenv("STRAW_AUTH_TOKEN")
}
