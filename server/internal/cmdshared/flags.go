package cmdshared

import "flag"

func ParseFlags() (string, bool) {
	configPath := flag.String("config", "", "path to the config file")
	healthcheck := flag.Bool("healthcheck", false, "probe the local /readyz endpoint and exit (for container healthchecks)")

	flag.Parse()

	return *configPath, *healthcheck
}
