package config

import (
	"errors"
	"math"
	"time"

	"github.com/beremaran/straw/server/internal/upstreamproxy"
)

const (
	Version                         = "v1"
	defaultEgressHealthPort         = 8090
	defaultEgressConcurrency        = 4
	defaultNATSServer               = "nats://127.0.0.1:4222"
	objectStorageBackendLocal       = "local"
	objectStorageBackendS3          = "s3"
	defaultMaxObjectBytes           = int64(1 << 30)
	defaultMaxPartBytes             = int64(16 << 20)
	defaultReceiptRetentionSeconds  = int64(86400)
	defaultReceiptAssignmentSeconds = int64(300)
	defaultReceiptCleanupSeconds    = int64(3600)
)

const (
	MaxRequestTimeoutMS = uint64(math.MaxInt64 / int64(time.Millisecond))
	maxConfigFileBytes  = 4 << 20
)

var (
	errMissingControlSection  = errors.New("missing control section")
	errMissingEgressSection   = errors.New("missing egress section")
	errUnexpectedTrailingJSON = errors.New("unexpected trailing JSON data")
	errConfigTooLarge         = errors.New("configuration exceeds 4 MiB")
	errInvalidConfigUTF8      = errors.New("decode config: invalid UTF-8")
	errInvalidConfigVersion   = errors.New("invalid config_version")
	errInvalidAPIPort         = errors.New("server.api_port must be between 1 and 65535")
	errInvalidMetricsPort     = errors.New("server.metrics_port must be between 1 and 65535")
	errInvalidRequestTimeout  = errors.New("request.max_timeout_ms exceeds the time.Duration range")
	errInvalidRequestLimits   = errors.New("control request or transport limit is invalid")
	errInvalidHealthPort      = errors.New("health_port must be between 1 and 65535")
	errInvalidHeartbeat       = errors.New("heartbeat_interval_ms must be positive")
	errInvalidRuntimeHistory  = errors.New("runtime_admin.history_limit must be between 1 and 64")
	errInvalidRuntimeState    = errors.New("runtime_state.backend must be memory or jetstream")
	errInvalidRuntimeStateTTL = errors.New("runtime_state TTLs must be positive and request_ttl_ms must exceed max_timeout_ms")
	errInvalidObjectStorage   = errors.New("object_storage configuration is invalid")
	errInvalidEgressPoolRef   = errors.New("egress capabilities contain an invalid pool reference")
	errDuplicateEgressPool    = errors.New("egress capabilities contain a duplicate pool membership")
	errInvalidUpstreamProxy   = errors.New("invalid egress upstream proxy configuration")
	errInvalidEgressTuning    = errors.New("egress tuning value is invalid")
	errInvalidEgressCountry   = errors.New("egress capabilities contain an invalid country code")
)

type File struct {
	ConfigVersion string         `json:"config_version"`
	Control       *ControlConfig `json:"control,omitempty"`
	Egress        *EgressConfig  `json:"egress,omitempty"`
}
type ControlConfig struct {
	Server        ControlServerConfig    `json:"server"`
	Request       ControlRequestConfig   `json:"request"`
	Transport     ControlTransportConfig `json:"transport"`
	NATS          NATSConfig             `json:"nats"`
	RuntimeAdmin  RuntimeAdminConfig     `json:"runtime_admin"`
	RuntimeState  RuntimeStateConfig     `json:"runtime_state"`
	ObjectStorage ObjectStorageConfig    `json:"object_storage"`
}
type ObjectStorageConfig struct {
	Enabled                bool   `json:"enabled"`
	Backend                string `json:"backend"`
	LocalDirectory         string `json:"local_directory,omitempty"`
	Endpoint               string `json:"endpoint,omitempty"`
	Bucket                 string `json:"bucket,omitempty"`
	Region                 string `json:"region,omitempty"`
	AccessKeyEnv           string `json:"access_key_env,omitempty"`
	SecretKeyEnv           string `json:"secret_key_env,omitempty"`
	SessionTokenEnv        string `json:"session_token_env,omitempty"`
	SigningKeyEnv          string `json:"signing_key_env,omitempty"`
	DownloadBaseURL        string `json:"download_base_url,omitempty"`
	MaxObjectBytes         int64  `json:"max_object_bytes,omitempty"`
	MaxPartBytes           int64  `json:"max_part_bytes,omitempty"`
	RetentionSeconds       int64  `json:"retention_seconds,omitempty"`
	AssignmentTTLSeconds   int64  `json:"assignment_ttl_seconds,omitempty"`
	CleanupIntervalSeconds int64  `json:"cleanup_interval_seconds,omitempty"`
	ServerSideEncryption   string `json:"server_side_encryption,omitempty"`
	KMSKeyID               string `json:"kms_key_id,omitempty"`
}
type RuntimeStateConfig struct {
	Backend            string `json:"backend"`
	Bucket             string `json:"bucket"`
	Prefix             string `json:"prefix"`
	InstanceIDEnv      string `json:"instance_id_env"`
	WorkerTTLMS        int    `json:"worker_ttl_ms"`
	RequestTTLMS       int    `json:"request_ttl_ms"`
	InstanceTTLMS      int    `json:"instance_ttl_ms"`
	OperationTimeoutMS int    `json:"operation_timeout_ms"`
}
type RuntimeAdminConfig struct {
	Enabled      bool   `json:"enabled"`
	TokenEnv     string `json:"token_env"`
	Bucket       string `json:"bucket"`
	HistoryLimit uint8  `json:"history_limit"`
}
type ControlServerConfig struct {
	Host        string `json:"host"`
	APIPort     int    `json:"api_port"`
	MetricsPort int    `json:"metrics_port"`
}
type ControlRequestConfig struct {
	MaxInlineRequestBodyBytes  uint64 `json:"max_inline_request_body_bytes"`
	MaxInlineResponseBodyBytes uint64 `json:"max_inline_response_body_bytes"`
	MaxTimeoutMs               uint64 `json:"max_timeout_ms"`
}
type ControlTransportConfig struct {
	MaxFrameDataBytes uint64 `json:"max_frame_data_bytes"`
}
type NATSConfig struct {
	Servers             []string `json:"servers"`
	UserCredentialsFile string   `json:"user_credentials_file,omitempty"`
	UsernameEnv         string   `json:"username_env,omitempty"`
	PasswordEnv         string   `json:"password_env,omitempty"`
	ReconnectAttempts   int      `json:"reconnect_attempts,omitempty"`
	ReconnectWaitMS     int      `json:"reconnect_wait_ms,omitempty"`
	PingIntervalMS      int      `json:"ping_interval_ms,omitempty"`
	MaxPingFailures     int      `json:"max_ping_failures,omitempty"`
	MaxPayloadBytes     *uint64  `json:"max_payload_bytes,omitempty"`
}
type EgressConfig struct {
	WorkerID               string                             `json:"worker_id"`
	HeartbeatIntervalMs    int                                `json:"heartbeat_interval_ms"`
	HealthPort             int                                `json:"health_port"`
	NATS                   NATSConfig                         `json:"nats"`
	Capabilities           EgressCapabilities                 `json:"capabilities,omitzero"`
	UpstreamProxies        []upstreamproxy.Config             `json:"upstream_proxies,omitempty"`
	UpstreamConnectionPool EgressUpstreamConnectionPoolConfig `json:"upstream_connection_pool"`
	HTTP2                  EgressHTTP2Config                  `json:"http2"`
}
type EgressCapabilities struct {
	AllowedPools          []EgressPoolRef `json:"allowed_pools,omitempty"`
	Tags                  []string        `json:"tags,omitempty"`
	Countries             []string        `json:"countries,omitempty"`
	Regions               []string        `json:"regions,omitempty"`
	IPTypes               []string        `json:"ip_types,omitempty"`
	SupportedIngressModes []string        `json:"supported_ingress_modes,omitempty"`
	MaxConcurrency        uint32          `json:"max_concurrency,omitempty"`
}
type EgressPoolRef struct {
	DeploymentID    string `json:"deployment_id,omitempty"`
	PoolID          string `json:"pool_id"`
	UpstreamProxyID string `json:"upstream_proxy_id,omitempty"`
}
type EgressUpstreamConnectionPoolConfig struct {
	Enabled             bool `json:"enabled"`
	MaxIdleConnsPerHost int  `json:"max_idle_conns_per_host"`
	IdleTimeoutMS       int  `json:"idle_timeout_ms"`
	MaxLifetimeMS       int  `json:"max_lifetime_ms"`
}
type EgressHTTP2Config struct {
	Enabled            bool `json:"enabled"`
	FallbackCacheTTLMS int  `json:"fallback_cache_ttl_ms"`
}
