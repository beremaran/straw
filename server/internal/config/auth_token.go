package config

import "os"

func AuthToken() string {
	return os.Getenv("STRAW_AUTH_TOKEN")
}
