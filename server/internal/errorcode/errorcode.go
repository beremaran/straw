package errorcode

const (
	AuthFailure = "auth_failure"

	InvalidRequest = "invalid_request"

	DestinationDenied = "destination_denied"

	HeaderInjectionFailed = "header_injection_failed"

	UnsupportedIngressMode = "unsupported_ingress_mode"

	RouteNoMatch = "route_no_match"

	RouteUnavailable = "route_unavailable"

	StickySessionUnavailable = "sticky_session_unavailable"

	ExecutorCapacityExhausted = "executor_capacity_exhausted"

	AssignmentTimeout = "assignment_timeout"

	WorkerDisconnected = "worker_disconnected"

	TransportUnavailable = "transport_unavailable"

	ProtocolError = "protocol_error"

	TimeoutExceeded = "timeout_exceeded"

	UnsupportedFingerprint = "unsupported_fingerprint"

	UpstreamDNSFailure = "upstream_dns_failure"

	UpstreamTLSFailure = "upstream_tls_failure"

	UpstreamConnectionRefused = "upstream_connection_refused"

	UpstreamConnectTimeout = "upstream_connect_timeout"

	UpstreamReset = "upstream_reset"

	UpstreamProxyFailure = "upstream_proxy_failure"

	StreamUploadAborted = "stream_upload_aborted"

	StreamDownloadAborted = "stream_download_aborted"

	BodyRefUnavailable = "body_ref_unavailable"

	BodyTooLarge = "body_too_large"

	ControlInternalError = "control_internal_error"

	ExecutorInternalError = "executor_internal_error"

	Cancelled = "cancelled"
)
