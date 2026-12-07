package receipt

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/objectstore"
)

type Direction string

type State string

const (
	DirectionRequest        Direction = "request"
	DirectionResponse       Direction = "response"
	StateUploading          State     = "uploading"
	StateVerifying          State     = "verifying"
	StateVerified           State     = "verified"
	StateAssigned           State     = "assigned"
	StateConsumed           State     = "consumed"
	StateRejected           State     = "rejected"
	StateCancelled          State     = "cancelled"
	StateExpired            State     = "expired"
	receiptIDPrefix                   = "rcpt_"
	receiptIDRandomBytes              = 16
	sha256HexBytes                    = 64
	minimumSigningKeyBytes            = 32
	maxStoredReceiptIDBytes           = 256
	hexCharsPerByte                   = 2
)

func ParseDirection(value string) (Direction, error) {
	direction := Direction(value)
	switch direction {
	case DirectionRequest, DirectionResponse:
		return direction, nil
	default:
		return "", ErrInvalid
	}
}

func ParseState(value string) (State, error) {
	state := State(value)
	switch state {
	case StateUploading, StateVerifying, StateVerified, StateAssigned, StateConsumed, StateRejected, StateCancelled, StateExpired:
		return state, nil
	default:
		return "", ErrInvalid
	}
}

var (
	ErrNotFound = errors.New("receipt not found")

	ErrConflict = errors.New("receipt state conflict")

	ErrInvalid = errors.New("invalid receipt")

	ErrUnauthorized = errors.New("receipt download unauthorized")
)

type Config struct {
	DownloadBaseURL string
	SigningKey      []byte
	MaxObjectBytes  int64
	MaxPartBytes    int64
	Retention       time.Duration
	AssignmentTTL   time.Duration
	Now             func() time.Time
}

type Part struct {
	Number    int    `json:"number"`
	SizeBytes int64  `json:"size_bytes"`
	SHA256Hex string `json:"sha256_hex"`
}

type Record struct {
	ID                  string    `json:"receipt_id"`
	DeploymentID        string    `json:"-"`
	Direction           Direction `json:"direction"`
	State               State     `json:"state"`
	SizeBytes           int64     `json:"size_bytes"`
	SHA256Hex           string    `json:"sha256_hex"`
	Parts               []Part    `json:"parts,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	ExpiresAt           time.Time `json:"expires_at"`
	AssignedRequestID   string    `json:"assigned_request_id,omitempty"`
	AssignmentExpiresAt time.Time `json:"assignment_expires_at,omitzero"`
	Failure             string    `json:"failure,omitempty"`
	IdempotencyKey      string    `json:"-"`
}

type CreateInput struct {
	Direction                 Direction
	SizeBytes                 int64
	SHA256Hex, IdempotencyKey string
}

type Service struct {
	store                                                                objectstore.Store
	records                                                              objectRecordRepository
	cfg                                                                  Config
	mu                                                                   sync.Mutex
	created, parts, verified, rejected, assigned, consumed, expiredCount atomic.Uint64
}

type Stats struct {
	Created, Parts, Verified, Rejected, Assigned, Consumed, Expired uint64
}

func (s *Service) Stats() Stats {
	return Stats{Created: s.created.Load(), Parts: s.parts.Load(), Verified: s.verified.Load(), Rejected: s.rejected.Load(), Assigned: s.assigned.Load(), Consumed: s.consumed.Load(), Expired: s.expiredCount.Load()}
}

func New(store objectstore.Store, cfg Config) (*Service, error) {
	if store == nil {
		return nil, errors.New("receipt object store is required")
	}

	if len(cfg.SigningKey) < minimumSigningKeyBytes {
		return nil, errors.New("receipt signing key must be at least 32 bytes")
	}

	if cfg.DownloadBaseURL == "" {
		return nil, errors.New("receipt download base URL is required")
	}

	if cfg.Now == nil {
		cfg.Now = time.Now
	}

	return &Service{store: store, records: objectRecordRepository{store: store}, cfg: cfg}, nil
}
