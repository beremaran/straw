package natsx

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"

	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

type Connection struct {
	*nats.Conn
}

var errNATSMaxPayloadNegative = errors.New("nats max payload must be non-negative")

type ConnectOptions struct {
	Servers             []string
	UserCredentialsFile string
	Username            string
	Password            string
	ReconnectAttempts   int
	ReconnectWait       time.Duration
	PingInterval        time.Duration
	MaxPingFailures     int
}

func Connect(opts ConnectOptions) (*Connection, error) {
	natsOpts := []nats.Option{
		nats.DontRandomize(),
		nats.MaxReconnects(opts.ReconnectAttempts),
		nats.ReconnectWait(opts.ReconnectWait),
		nats.PingInterval(opts.PingInterval),
		nats.MaxPingsOutstanding(opts.MaxPingFailures),
	}

	if opts.UserCredentialsFile != "" {
		natsOpts = append(natsOpts, nats.UserCredentials(opts.UserCredentialsFile))
	}

	if opts.Username != "" || opts.Password != "" {
		natsOpts = append(natsOpts, nats.UserInfo(opts.Username, opts.Password))
	}

	conn, err := nats.Connect(joinServers(opts.Servers), natsOpts...)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}

	return &Connection{Conn: conn}, nil
}

func ValidateConnectedMaxPayload(conn *Connection, maxFrameDataBytes, maxInlineRequestBodyBytes, maxInlineResponseBodyBytes uint64) error {
	maxPayload := conn.MaxPayload()
	if maxPayload < 0 {
		return fmt.Errorf("%w: %d", errNATSMaxPayloadNegative, maxPayload)
	}

	maxPayloadBytes := uint64(maxPayload)

	err := sdkegress.ValidateMaxPayload(&maxPayloadBytes, maxFrameDataBytes, maxInlineRequestBodyBytes, maxInlineResponseBodyBytes)
	if err != nil {
		return fmt.Errorf("validate configured payload limits: %w", err)
	}

	return nil
}

func joinServers(servers []string) string {
	return strings.Join(servers, ",")
}
