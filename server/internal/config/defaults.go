package config

func (c *ControlConfig) applyDefaults() {
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}

	if c.Server.APIPort == 0 {
		c.Server.APIPort = 8080
	}

	if c.Server.MetricsPort == 0 {
		c.Server.MetricsPort = 9090
	}

	c.RuntimeAdmin.applyDefaults()
	c.RuntimeState.applyDefaults()
	c.ObjectStorage.applyDefaults()

	if c.Request.MaxInlineRequestBodyBytes == 0 {
		c.Request.MaxInlineRequestBodyBytes = 1_048_576
	}

	if c.Request.MaxInlineResponseBodyBytes == 0 {
		c.Request.MaxInlineResponseBodyBytes = 1_048_576
	}

	if c.Request.MaxTimeoutMs == 0 {
		c.Request.MaxTimeoutMs = 120_000
	}

	if c.Transport.MaxFrameDataBytes == 0 {
		c.Transport.MaxFrameDataBytes = 1_048_576
	}

	c.NATS.applyDefaults()
}

func (o *ObjectStorageConfig) applyDefaults() {
	o.applyBackendDefaults()
	o.applyEnvironmentDefaults()
	o.applyLimitDefaults()
}

func (o *ObjectStorageConfig) applyBackendDefaults() {
	if o.Backend == "" {
		o.Backend = objectStorageBackendLocal
	}

	if o.LocalDirectory == "" {
		o.LocalDirectory = ".straw/objects"
	}

	if o.Region == "" {
		o.Region = "us-east-1"
	}
}

func (o *ObjectStorageConfig) applyEnvironmentDefaults() {
	if o.AccessKeyEnv == "" {
		o.AccessKeyEnv = "STRAW_S3_ACCESS_KEY"
	}

	if o.SecretKeyEnv == "" {
		o.SecretKeyEnv = "STRAW_S3_SECRET_KEY"
	}

	if o.SessionTokenEnv == "" {
		o.SessionTokenEnv = "STRAW_S3_SESSION_TOKEN"
	}

	if o.SigningKeyEnv == "" {
		o.SigningKeyEnv = "STRAW_RECEIPT_SIGNING_KEY"
	}

	if o.DownloadBaseURL == "" {
		o.DownloadBaseURL = "http://control:8080"
	}
}

func (o *ObjectStorageConfig) applyLimitDefaults() {
	if o.MaxObjectBytes == 0 {
		o.MaxObjectBytes = defaultMaxObjectBytes
	}

	if o.MaxPartBytes == 0 {
		o.MaxPartBytes = defaultMaxPartBytes
	}

	if o.RetentionSeconds == 0 {
		o.RetentionSeconds = defaultReceiptRetentionSeconds
	}

	if o.AssignmentTTLSeconds == 0 {
		o.AssignmentTTLSeconds = defaultReceiptAssignmentSeconds
	}

	if o.CleanupIntervalSeconds == 0 {
		o.CleanupIntervalSeconds = defaultReceiptCleanupSeconds
	}
}

func (r *RuntimeStateConfig) applyDefaults() {
	if r.Backend == "" {
		r.Backend = "memory"
	}

	if r.Bucket == "" {
		r.Bucket = "STRAW_RUNTIME_STATE"
	}

	if r.Prefix == "" {
		r.Prefix = "straw"
	}

	if r.InstanceIDEnv == "" {
		r.InstanceIDEnv = "STRAW_CONTROL_INSTANCE_ID"
	}

	if r.WorkerTTLMS == 0 {
		r.WorkerTTLMS = 30000
	}

	if r.RequestTTLMS == 0 {
		r.RequestTTLMS = 130000
	}

	if r.InstanceTTLMS == 0 {
		r.InstanceTTLMS = 15000
	}

	if r.OperationTimeoutMS == 0 {
		r.OperationTimeoutMS = 1000
	}
}

func (r *RuntimeAdminConfig) applyDefaults() {
	if r.TokenEnv == "" {
		r.TokenEnv = "STRAW_ADMIN_TOKEN"
	}

	if r.Bucket == "" {
		r.Bucket = "STRAW_RUNTIME_CONFIG"
	}

	if r.HistoryLimit == 0 {
		r.HistoryLimit = 64
	}
}
