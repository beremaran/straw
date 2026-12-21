package config

import (
	"errors"
	"fmt"
)

var errInvalidNATSConfig = errors.New("nats configuration is invalid")

func (n NATSConfig) validate() error {
	if (n.UsernameEnv == "") != (n.PasswordEnv == "") {
		return fmt.Errorf("%w: nats.username_env and nats.password_env must be set together", errInvalidNATSConfig)
	}

	if n.UserCredentialsFile != "" && (n.UsernameEnv != "" || n.PasswordEnv != "") {
		return fmt.Errorf("%w: nats.user_credentials_file cannot be combined with nats.username_env or nats.password_env", errInvalidNATSConfig)
	}

	for _, check := range []struct {
		path  string
		value int
	}{
		{path: "nats.reconnect_attempts", value: n.ReconnectAttempts},
		{path: "nats.reconnect_wait_ms", value: n.ReconnectWaitMS},
		{path: "nats.ping_interval_ms", value: n.PingIntervalMS},
		{path: "nats.max_ping_failures", value: n.MaxPingFailures},
	} {
		if check.value < 0 {
			return fmt.Errorf("%w: %s must not be negative", errInvalidNATSConfig, check.path)
		}
	}

	if n.MaxPayloadBytes != nil && *n.MaxPayloadBytes == 0 {
		return fmt.Errorf("%w: nats.max_payload_bytes must be positive", errInvalidNATSConfig)
	}

	return nil
}
