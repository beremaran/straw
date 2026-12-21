package config

import (
	"fmt"
	"math"
	"net/url"

	egress "github.com/beremaran/straw/sdks/go/egress"
)

func (c ControlConfig) validate() error {
	if c.Server.APIPort < 1 || c.Server.APIPort > 65535 {
		return fmt.Errorf("%w: %d", errInvalidAPIPort, c.Server.APIPort)
	}

	if c.Server.MetricsPort < 1 || c.Server.MetricsPort > 65535 {
		return fmt.Errorf("%w: %d", errInvalidMetricsPort, c.Server.MetricsPort)
	}

	for _, check := range []struct {
		path  string
		value uint64
	}{
		{path: "request.max_inline_request_body_bytes", value: c.Request.MaxInlineRequestBodyBytes},
		{path: "request.max_inline_response_body_bytes", value: c.Request.MaxInlineResponseBodyBytes},
		{path: "request.max_timeout_ms", value: c.Request.MaxTimeoutMs},
		{path: "transport.max_frame_data_bytes", value: c.Transport.MaxFrameDataBytes},
	} {
		if check.value < 1 {
			return fmt.Errorf("%w: %s must be positive", errInvalidRequestLimits, check.path)
		}
	}

	if c.Request.MaxTimeoutMs > MaxRequestTimeoutMS {
		return errInvalidRequestTimeout
	}

	err := egress.ValidateMaxPayload(c.NATS.MaxPayloadBytes, c.Transport.MaxFrameDataBytes, c.Request.MaxInlineRequestBodyBytes, c.Request.MaxInlineResponseBodyBytes)
	if err != nil {
		return err
	}

	if c.RuntimeAdmin.Enabled && (c.RuntimeAdmin.HistoryLimit < 1 || c.RuntimeAdmin.HistoryLimit > 64) {
		return fmt.Errorf("%w: %d", errInvalidRuntimeHistory, c.RuntimeAdmin.HistoryLimit)
	}

	err = c.NATS.validate()
	if err != nil {
		return err
	}

	err = c.RuntimeState.validate(c.Request.MaxTimeoutMs)
	if err != nil {
		return err
	}

	return c.ObjectStorage.validate()
}

func (o ObjectStorageConfig) validate() error {
	if !o.Enabled {
		return nil
	}

	err := o.validateBackend()
	if err != nil {
		return err
	}

	err = o.validateURLs()
	if err != nil {
		return err
	}

	err = o.validateLimits()
	if err != nil {
		return err
	}

	return o.validateEncryption()
}

func (o ObjectStorageConfig) validateBackend() error {
	if o.Backend != objectStorageBackendLocal && o.Backend != objectStorageBackendS3 {
		return fmt.Errorf("%w: object_storage.backend must be local or s3, got %q", errInvalidObjectStorage, o.Backend)
	}

	if o.Backend == objectStorageBackendLocal && o.LocalDirectory == "" {
		return fmt.Errorf("%w: object_storage.local_directory is required", errInvalidObjectStorage)
	}

	if o.Backend == objectStorageBackendS3 && o.Endpoint == "" {
		return fmt.Errorf("%w: object_storage.endpoint is required for backend s3", errInvalidObjectStorage)
	}

	if o.Backend == objectStorageBackendS3 && o.Bucket == "" {
		return fmt.Errorf("%w: object_storage.bucket is required for backend s3", errInvalidObjectStorage)
	}

	return nil
}

func (o ObjectStorageConfig) validateURLs() error {
	parsed, err := url.Parse(o.DownloadBaseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%w: object_storage.download_base_url must be absolute", errInvalidObjectStorage)
	}

	if o.Backend == objectStorageBackendS3 {
		parsed, err = url.Parse(o.Endpoint)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("%w: object_storage.endpoint must be absolute", errInvalidObjectStorage)
		}
	}

	return nil
}

func (o ObjectStorageConfig) validateLimits() error {
	if o.MaxObjectBytes < 1 {
		return fmt.Errorf("%w: object_storage.max_object_bytes must be positive", errInvalidObjectStorage)
	}

	if o.MaxPartBytes < 1 || o.MaxPartBytes > o.MaxObjectBytes {
		return fmt.Errorf("%w: object_storage.max_part_bytes must be positive and not exceed object_storage.max_object_bytes", errInvalidObjectStorage)
	}

	for _, check := range []struct {
		path  string
		value int64
	}{
		{path: "object_storage.retention_seconds", value: o.RetentionSeconds},
		{path: "object_storage.assignment_ttl_seconds", value: o.AssignmentTTLSeconds},
		{path: "object_storage.cleanup_interval_seconds", value: o.CleanupIntervalSeconds},
	} {
		if check.value < 1 {
			return fmt.Errorf("%w: %s must be positive", errInvalidObjectStorage, check.path)
		}
	}

	return nil
}

func (o ObjectStorageConfig) validateEncryption() error {
	if o.ServerSideEncryption != "" && o.ServerSideEncryption != "AES256" && o.ServerSideEncryption != "aws:kms" {
		return fmt.Errorf("%w: object_storage.server_side_encryption must be AES256 or aws:kms", errInvalidObjectStorage)
	}

	if o.ServerSideEncryption == "aws:kms" && o.KMSKeyID == "" {
		return fmt.Errorf("%w: object_storage.kms_key_id is required for server_side_encryption aws:kms", errInvalidObjectStorage)
	}

	return nil
}

func (r RuntimeStateConfig) validate(maxTimeoutMS uint64) error {
	if r.Backend != "memory" && r.Backend != "jetstream" {
		return fmt.Errorf("%w: %q", errInvalidRuntimeState, r.Backend)
	}

	return r.validateTTLs(maxTimeoutMS)
}

func (r RuntimeStateConfig) validateTTLs(maxTimeoutMS uint64) error {
	for _, check := range []struct {
		path  string
		value int
	}{
		{path: "runtime_state.worker_ttl_ms", value: r.WorkerTTLMS},
		{path: "runtime_state.request_ttl_ms", value: r.RequestTTLMS},
		{path: "runtime_state.instance_ttl_ms", value: r.InstanceTTLMS},
		{path: "runtime_state.operation_timeout_ms", value: r.OperationTimeoutMS},
	} {
		if check.value < 1 {
			return fmt.Errorf("%w: %s must be positive", errInvalidRuntimeStateTTL, check.path)
		}
	}

	if maxTimeoutMS > uint64(math.MaxInt64) || r.RequestTTLMS <= int(maxTimeoutMS) {
		return fmt.Errorf("%w: runtime_state.request_ttl_ms must exceed request.max_timeout_ms", errInvalidRuntimeStateTTL)
	}

	for _, check := range []struct {
		path  string
		value int
	}{
		{path: "runtime_state.worker_ttl_ms", value: r.WorkerTTLMS},
		{path: "runtime_state.request_ttl_ms", value: r.RequestTTLMS},
		{path: "runtime_state.instance_ttl_ms", value: r.InstanceTTLMS},
	} {
		if check.value < 1000 {
			return fmt.Errorf("%w: %s must be at least 1000 ms", errInvalidRuntimeStateTTL, check.path)
		}
	}

	return nil
}
