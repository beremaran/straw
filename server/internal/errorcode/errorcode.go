// Package errorcode is the canonical source for the error-code strings the
// control plane and egress worker share. It exists so both jobs emit the same
// value for the same code instead of repeating literals that can drift.
package errorcode

// Canonical error-code strings.
const (
	// AuthFailure is returned when a bearer token is invalid or revoked.
	AuthFailure = "auth_failure"
	// InvalidRequest is returned when the request is malformed or incomplete.
	InvalidRequest = "invalid_request"
	// DestinationDenied is returned when a deny rule matches the request.
	DestinationDenied = "destination_denied"
	// HeaderInjectionFailed is returned when a Control-resolved injection operation is invalid.
	HeaderInjectionFailed = "header_injection_failed"
	// UnsupportedIngressMode is returned when the endpoint rejects the mode.
	UnsupportedIngressMode = "unsupported_ingress_mode"
	// RouteNoMatch is returned when no routing rule matches the request.
	RouteNoMatch = "route_no_match"
	// RouteUnavailable is returned when a rule matches but no executor is eligible.
	RouteUnavailable = "route_unavailable"
	// StickySessionUnavailable is returned when a sticky target cannot be honored.
	StickySessionUnavailable = "sticky_session_unavailable"
	// ExecutorCapacityExhausted is returned when every executor is saturated.
	ExecutorCapacityExhausted = "executor_capacity_exhausted"
	// AssignmentTimeout is returned when Control does not receive an assignment ack in time.
	AssignmentTimeout = "assignment_timeout"
	// WorkerDisconnected is returned when the worker connection drops mid-request.
	WorkerDisconnected = "worker_disconnected"
	// TransportUnavailable is returned when the NATS transport is unavailable.
	TransportUnavailable = "transport_unavailable"
	// ProtocolError is returned when a frame or sequence is invalid.
	ProtocolError = "protocol_error"
	// TimeoutExceeded is returned when a request deadline is exceeded.
	TimeoutExceeded = "timeout_exceeded"
	// UnsupportedFingerprint is returned when the worker cannot apply the requested preset.
	UnsupportedFingerprint = "unsupported_fingerprint"
	// UpstreamDNSFailure is returned when DNS resolution fails.
	UpstreamDNSFailure = "upstream_dns_failure"
	// UpstreamTLSFailure is returned when TLS negotiation fails.
	UpstreamTLSFailure = "upstream_tls_failure"
	// UpstreamConnectionRefused is returned when the upstream actively refuses the connection.
	UpstreamConnectionRefused = "upstream_connection_refused"
	// UpstreamConnectTimeout is returned when the upstream cannot be reached in time.
	UpstreamConnectTimeout = "upstream_connect_timeout"
	// UpstreamReset is returned when the upstream resets or closes early.
	UpstreamReset = "upstream_reset"
	// UpstreamProxyFailure is returned when an upstream proxy fails.
	UpstreamProxyFailure = "upstream_proxy_failure"
	// StreamUploadAborted is returned when an upload stream is interrupted.
	StreamUploadAborted = "stream_upload_aborted"
	// StreamDownloadAborted is returned when a download stream is interrupted.
	StreamDownloadAborted = "stream_download_aborted"
	// BodyRefUnavailable is returned when a receipt is missing, expired, or not eligible.
	BodyRefUnavailable = "body_ref_unavailable"
	// BodyTooLarge is returned when inline content exceeds the configured maximum.
	BodyTooLarge = "body_too_large"
	// ControlInternalError is returned for unexpected control-plane failures.
	ControlInternalError = "control_internal_error"
	// ExecutorInternalError is returned for unexpected executor failures.
	ExecutorInternalError = "executor_internal_error"
	// Cancelled is returned when a request is cancelled.
	Cancelled = "cancelled"
)
