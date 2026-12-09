package config

import (
	"fmt"
	"net/url"
)

func (c ControlConfig) validate() error {
	if c.Server.APIPort < 1 || c.Server.APIPort > 65535 {
		return fmt.Errorf("%w: %d", errInvalidAPIPort, c.Server.APIPort)
	}

	if c.Server.MetricsPort < 1 || c.Server.MetricsPort > 65535 {
		return fmt.Errorf("%w: %d", errInvalidMetricsPort, c.Server.MetricsPort)
	}

	if c.Request.MaxTimeoutMs > MaxRequestTimeoutMS {
		return errInvalidRequestTimeout
	}

	if c.RuntimeAdmin.Enabled && (c.RuntimeAdmin.HistoryLimit < 1 || c.RuntimeAdmin.HistoryLimit > 64) {
		return fmt.Errorf("%w: %d", errInvalidRuntimeHistory, c.RuntimeAdmin.HistoryLimit)
	}

	err := c.RuntimeState.validate(c.Request.MaxTimeoutMs)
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
		return fmt.Errorf("%w: backend must be local or s3", errInvalidObjectStorage)
	}

	if o.Backend == objectStorageBackendLocal && o.LocalDirectory == "" {
		return fmt.Errorf("%w: local_directory is required", errInvalidObjectStorage)
	}

	if o.Backend == objectStorageBackendS3 && (o.Endpoint == "" || o.Bucket == "") {
		return fmt.Errorf("%w: S3 endpoint and bucket are required", errInvalidObjectStorage)
	}

	return nil
}

func (o ObjectStorageConfig) validateURLs() error {
	parsed, err := url.Parse(o.DownloadBaseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%w: download_base_url must be absolute", errInvalidObjectStorage)
	}

	if o.Backend == objectStorageBackendS3 {
		parsed, err = url.Parse(o.Endpoint)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("%w: endpoint must be absolute", errInvalidObjectStorage)
		}
	}

	return nil
}

func (o ObjectStorageConfig) validateLimits() error {
	if o.MaxObjectBytes < 1 || o.MaxPartBytes < 1 || o.MaxPartBytes > o.MaxObjectBytes {
		return errInvalidObjectStorage
	}

	if o.RetentionSeconds < 1 || o.AssignmentTTLSeconds < 1 || o.CleanupIntervalSeconds < 1 {
		return errInvalidObjectStorage
	}

	return nil
}

func (o ObjectStorageConfig) validateEncryption() error {
	if o.ServerSideEncryption != "" && o.ServerSideEncryption != "AES256" && o.ServerSideEncryption != "aws:kms" {
		return fmt.Errorf("%w: server_side_encryption must be AES256 or aws:kms", errInvalidObjectStorage)
	}

	if o.ServerSideEncryption == "aws:kms" && o.KMSKeyID == "" {
		return fmt.Errorf("%w: kms_key_id is required for aws:kms", errInvalidObjectStorage)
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
	if r.WorkerTTLMS < 1 || r.RequestTTLMS < 1 || r.InstanceTTLMS < 1 || r.OperationTimeoutMS < 1 {
		return errInvalidRuntimeStateTTL
	}

	if uint64(r.RequestTTLMS) <= maxTimeoutMS {
		return errInvalidRuntimeStateTTL
	}

	if r.WorkerTTLMS < 1000 || r.RequestTTLMS < 1000 || r.InstanceTTLMS < 1000 {
		return fmt.Errorf("%w: JetStream key TTLs must be at least 1000 ms", errInvalidRuntimeStateTTL)
	}

	return nil
}
