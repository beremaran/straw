from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ErrorCode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ERROR_CODE_UNSPECIFIED: _ClassVar[ErrorCode]
    ERROR_CODE_AUTH_FAILURE: _ClassVar[ErrorCode]
    ERROR_CODE_INVALID_REQUEST: _ClassVar[ErrorCode]
    ERROR_CODE_DESTINATION_DENIED: _ClassVar[ErrorCode]
    ERROR_CODE_HEADER_INJECTION_FAILED: _ClassVar[ErrorCode]
    ERROR_CODE_CONFLICT: _ClassVar[ErrorCode]
    ERROR_CODE_UNSUPPORTED_INGRESS_MODE: _ClassVar[ErrorCode]
    ERROR_CODE_ROUTE_NO_MATCH: _ClassVar[ErrorCode]
    ERROR_CODE_ROUTE_UNAVAILABLE: _ClassVar[ErrorCode]
    ERROR_CODE_STICKY_SESSION_UNAVAILABLE: _ClassVar[ErrorCode]
    ERROR_CODE_EXECUTOR_CAPACITY_EXHAUSTED: _ClassVar[ErrorCode]
    ERROR_CODE_ASSIGNMENT_TIMEOUT: _ClassVar[ErrorCode]
    ERROR_CODE_WORKER_DISCONNECTED: _ClassVar[ErrorCode]
    ERROR_CODE_TRANSPORT_UNAVAILABLE: _ClassVar[ErrorCode]
    ERROR_CODE_PROTOCOL_ERROR: _ClassVar[ErrorCode]
    ERROR_CODE_TIMEOUT_EXCEEDED: _ClassVar[ErrorCode]
    ERROR_CODE_UNSUPPORTED_FINGERPRINT: _ClassVar[ErrorCode]
    ERROR_CODE_UPSTREAM_DNS_FAILURE: _ClassVar[ErrorCode]
    ERROR_CODE_UPSTREAM_TLS_FAILURE: _ClassVar[ErrorCode]
    ERROR_CODE_UPSTREAM_CONNECTION_REFUSED: _ClassVar[ErrorCode]
    ERROR_CODE_UPSTREAM_CONNECT_TIMEOUT: _ClassVar[ErrorCode]
    ERROR_CODE_UPSTREAM_RESET: _ClassVar[ErrorCode]
    ERROR_CODE_UPSTREAM_PROXY_FAILURE: _ClassVar[ErrorCode]
    ERROR_CODE_STREAM_UPLOAD_ABORTED: _ClassVar[ErrorCode]
    ERROR_CODE_STREAM_DOWNLOAD_ABORTED: _ClassVar[ErrorCode]
    ERROR_CODE_BODY_REF_UNAVAILABLE: _ClassVar[ErrorCode]
    ERROR_CODE_BODY_TOO_LARGE: _ClassVar[ErrorCode]
    ERROR_CODE_CONTROL_INTERNAL_ERROR: _ClassVar[ErrorCode]
    ERROR_CODE_EXECUTOR_INTERNAL_ERROR: _ClassVar[ErrorCode]
    ERROR_CODE_CANCELLED: _ClassVar[ErrorCode]

class TimeoutType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    TIMEOUT_TYPE_UNSPECIFIED: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_ASSIGNMENT_TIMEOUT: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_CONNECT_TIMEOUT: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_RESPONSE_HEADER_TIMEOUT: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_IDLE_TIMEOUT: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_UPLOAD_TIMEOUT: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_DOWNLOAD_TIMEOUT: _ClassVar[TimeoutType]
    TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT: _ClassVar[TimeoutType]

class AssignAckCode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ASSIGN_ACK_CODE_UNSPECIFIED: _ClassVar[AssignAckCode]
    ASSIGN_ACK_ACCEPTED: _ClassVar[AssignAckCode]
    ASSIGN_ACK_REJECTED_CAPACITY: _ClassVar[AssignAckCode]
    ASSIGN_ACK_REJECTED_DRAINING: _ClassVar[AssignAckCode]
    ASSIGN_ACK_REJECTED_UNSUPPORTED: _ClassVar[AssignAckCode]
    ASSIGN_ACK_REJECTED_ERROR: _ClassVar[AssignAckCode]

class RequestMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    REQUEST_MODE_UNSPECIFIED: _ClassVar[RequestMode]
    REQUEST_MODE_DECODED_HTTP: _ClassVar[RequestMode]
    REQUEST_MODE_RAW_TUNNEL: _ClassVar[RequestMode]

class ExecutorType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    EXECUTOR_TYPE_UNSPECIFIED: _ClassVar[ExecutorType]
    EXECUTOR_TYPE_EGRESS: _ClassVar[ExecutorType]

class IngressMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    INGRESS_MODE_UNSPECIFIED: _ClassVar[IngressMode]
    INGRESS_MODE_REST: _ClassVar[IngressMode]
    INGRESS_MODE_HTTP_PROXY: _ClassVar[IngressMode]
    INGRESS_MODE_CONNECT: _ClassVar[IngressMode]

class PayloadCaptureDecision(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PAYLOAD_CAPTURE_DECISION_NONE: _ClassVar[PayloadCaptureDecision]

class InjectionOperationType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    INJECTION_OPERATION_TYPE_UNSPECIFIED: _ClassVar[InjectionOperationType]
    INJECTION_OPERATION_TYPE_SET: _ClassVar[InjectionOperationType]
    INJECTION_OPERATION_TYPE_APPEND: _ClassVar[InjectionOperationType]
    INJECTION_OPERATION_TYPE_REMOVE: _ClassVar[InjectionOperationType]

class WorkerHealth(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    WORKER_HEALTH_UNSPECIFIED: _ClassVar[WorkerHealth]
    WORKER_HEALTH_READY: _ClassVar[WorkerHealth]

class SniHostMismatchPolicy(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SNI_HOST_MISMATCH_STRICT: _ClassVar[SniHostMismatchPolicy]

class RedirectPolicy(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    REDIRECT_POLICY_NO_FOLLOW: _ClassVar[RedirectPolicy]
    REDIRECT_POLICY_FOLLOW_STRICT: _ClassVar[RedirectPolicy]

class DestinationResolutionMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    DESTINATION_RESOLUTION_MODE_UNSPECIFIED: _ClassVar[DestinationResolutionMode]
    DESTINATION_RESOLUTION_DIRECT_LOCAL: _ClassVar[DestinationResolutionMode]
    DESTINATION_RESOLUTION_UPSTREAM_PROXY_REMOTE: _ClassVar[DestinationResolutionMode]
    DESTINATION_RESOLUTION_EXECUTOR_DELEGATED: _ClassVar[DestinationResolutionMode]
ERROR_CODE_UNSPECIFIED: ErrorCode
ERROR_CODE_AUTH_FAILURE: ErrorCode
ERROR_CODE_INVALID_REQUEST: ErrorCode
ERROR_CODE_DESTINATION_DENIED: ErrorCode
ERROR_CODE_HEADER_INJECTION_FAILED: ErrorCode
ERROR_CODE_CONFLICT: ErrorCode
ERROR_CODE_UNSUPPORTED_INGRESS_MODE: ErrorCode
ERROR_CODE_ROUTE_NO_MATCH: ErrorCode
ERROR_CODE_ROUTE_UNAVAILABLE: ErrorCode
ERROR_CODE_STICKY_SESSION_UNAVAILABLE: ErrorCode
ERROR_CODE_EXECUTOR_CAPACITY_EXHAUSTED: ErrorCode
ERROR_CODE_ASSIGNMENT_TIMEOUT: ErrorCode
ERROR_CODE_WORKER_DISCONNECTED: ErrorCode
ERROR_CODE_TRANSPORT_UNAVAILABLE: ErrorCode
ERROR_CODE_PROTOCOL_ERROR: ErrorCode
ERROR_CODE_TIMEOUT_EXCEEDED: ErrorCode
ERROR_CODE_UNSUPPORTED_FINGERPRINT: ErrorCode
ERROR_CODE_UPSTREAM_DNS_FAILURE: ErrorCode
ERROR_CODE_UPSTREAM_TLS_FAILURE: ErrorCode
ERROR_CODE_UPSTREAM_CONNECTION_REFUSED: ErrorCode
ERROR_CODE_UPSTREAM_CONNECT_TIMEOUT: ErrorCode
ERROR_CODE_UPSTREAM_RESET: ErrorCode
ERROR_CODE_UPSTREAM_PROXY_FAILURE: ErrorCode
ERROR_CODE_STREAM_UPLOAD_ABORTED: ErrorCode
ERROR_CODE_STREAM_DOWNLOAD_ABORTED: ErrorCode
ERROR_CODE_BODY_REF_UNAVAILABLE: ErrorCode
ERROR_CODE_BODY_TOO_LARGE: ErrorCode
ERROR_CODE_CONTROL_INTERNAL_ERROR: ErrorCode
ERROR_CODE_EXECUTOR_INTERNAL_ERROR: ErrorCode
ERROR_CODE_CANCELLED: ErrorCode
TIMEOUT_TYPE_UNSPECIFIED: TimeoutType
TIMEOUT_TYPE_ASSIGNMENT_TIMEOUT: TimeoutType
TIMEOUT_TYPE_CONNECT_TIMEOUT: TimeoutType
TIMEOUT_TYPE_RESPONSE_HEADER_TIMEOUT: TimeoutType
TIMEOUT_TYPE_IDLE_TIMEOUT: TimeoutType
TIMEOUT_TYPE_UPLOAD_TIMEOUT: TimeoutType
TIMEOUT_TYPE_DOWNLOAD_TIMEOUT: TimeoutType
TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT: TimeoutType
ASSIGN_ACK_CODE_UNSPECIFIED: AssignAckCode
ASSIGN_ACK_ACCEPTED: AssignAckCode
ASSIGN_ACK_REJECTED_CAPACITY: AssignAckCode
ASSIGN_ACK_REJECTED_DRAINING: AssignAckCode
ASSIGN_ACK_REJECTED_UNSUPPORTED: AssignAckCode
ASSIGN_ACK_REJECTED_ERROR: AssignAckCode
REQUEST_MODE_UNSPECIFIED: RequestMode
REQUEST_MODE_DECODED_HTTP: RequestMode
REQUEST_MODE_RAW_TUNNEL: RequestMode
EXECUTOR_TYPE_UNSPECIFIED: ExecutorType
EXECUTOR_TYPE_EGRESS: ExecutorType
INGRESS_MODE_UNSPECIFIED: IngressMode
INGRESS_MODE_REST: IngressMode
INGRESS_MODE_HTTP_PROXY: IngressMode
INGRESS_MODE_CONNECT: IngressMode
PAYLOAD_CAPTURE_DECISION_NONE: PayloadCaptureDecision
INJECTION_OPERATION_TYPE_UNSPECIFIED: InjectionOperationType
INJECTION_OPERATION_TYPE_SET: InjectionOperationType
INJECTION_OPERATION_TYPE_APPEND: InjectionOperationType
INJECTION_OPERATION_TYPE_REMOVE: InjectionOperationType
WORKER_HEALTH_UNSPECIFIED: WorkerHealth
WORKER_HEALTH_READY: WorkerHealth
SNI_HOST_MISMATCH_STRICT: SniHostMismatchPolicy
REDIRECT_POLICY_NO_FOLLOW: RedirectPolicy
REDIRECT_POLICY_FOLLOW_STRICT: RedirectPolicy
DESTINATION_RESOLUTION_MODE_UNSPECIFIED: DestinationResolutionMode
DESTINATION_RESOLUTION_DIRECT_LOCAL: DestinationResolutionMode
DESTINATION_RESOLUTION_UPSTREAM_PROXY_REMOTE: DestinationResolutionMode
DESTINATION_RESOLUTION_EXECUTOR_DELEGATED: DestinationResolutionMode

class Envelope(_message.Message):
    __slots__ = ("request_id", "deployment_id", "trace_id", "deadline_unix_ms", "protocol_major", "protocol_minor", "attempt", "trace_context", "register_request", "register_ack", "heartbeat_request", "heartbeat_ack", "assign_request", "assign_ack", "stream_frame")
    REQUEST_ID_FIELD_NUMBER: _ClassVar[int]
    DEPLOYMENT_ID_FIELD_NUMBER: _ClassVar[int]
    TRACE_ID_FIELD_NUMBER: _ClassVar[int]
    DEADLINE_UNIX_MS_FIELD_NUMBER: _ClassVar[int]
    PROTOCOL_MAJOR_FIELD_NUMBER: _ClassVar[int]
    PROTOCOL_MINOR_FIELD_NUMBER: _ClassVar[int]
    ATTEMPT_FIELD_NUMBER: _ClassVar[int]
    TRACE_CONTEXT_FIELD_NUMBER: _ClassVar[int]
    REGISTER_REQUEST_FIELD_NUMBER: _ClassVar[int]
    REGISTER_ACK_FIELD_NUMBER: _ClassVar[int]
    HEARTBEAT_REQUEST_FIELD_NUMBER: _ClassVar[int]
    HEARTBEAT_ACK_FIELD_NUMBER: _ClassVar[int]
    ASSIGN_REQUEST_FIELD_NUMBER: _ClassVar[int]
    ASSIGN_ACK_FIELD_NUMBER: _ClassVar[int]
    STREAM_FRAME_FIELD_NUMBER: _ClassVar[int]
    request_id: str
    deployment_id: str
    trace_id: str
    deadline_unix_ms: int
    protocol_major: int
    protocol_minor: int
    attempt: int
    trace_context: bytes
    register_request: RegisterRequest
    register_ack: RegisterAck
    heartbeat_request: HeartbeatRequest
    heartbeat_ack: HeartbeatAck
    assign_request: AssignRequest
    assign_ack: AssignAck
    stream_frame: StreamFrame
    def __init__(self, request_id: _Optional[str] = ..., deployment_id: _Optional[str] = ..., trace_id: _Optional[str] = ..., deadline_unix_ms: _Optional[int] = ..., protocol_major: _Optional[int] = ..., protocol_minor: _Optional[int] = ..., attempt: _Optional[int] = ..., trace_context: _Optional[bytes] = ..., register_request: _Optional[_Union[RegisterRequest, _Mapping]] = ..., register_ack: _Optional[_Union[RegisterAck, _Mapping]] = ..., heartbeat_request: _Optional[_Union[HeartbeatRequest, _Mapping]] = ..., heartbeat_ack: _Optional[_Union[HeartbeatAck, _Mapping]] = ..., assign_request: _Optional[_Union[AssignRequest, _Mapping]] = ..., assign_ack: _Optional[_Union[AssignAck, _Mapping]] = ..., stream_frame: _Optional[_Union[StreamFrame, _Mapping]] = ...) -> None: ...

class RegisterRequest(_message.Message):
    __slots__ = ("worker_id", "executor_type", "protocol_major", "protocol_minor", "software_version", "allowed_pools", "tags", "countries", "regions", "ip_types", "supported_ingress_modes", "max_concurrency", "initial_draining", "supported_fingerprint_profiles")
    class PoolRef(_message.Message):
        __slots__ = ("deployment_id", "pool_id", "upstream_proxy_id")
        DEPLOYMENT_ID_FIELD_NUMBER: _ClassVar[int]
        POOL_ID_FIELD_NUMBER: _ClassVar[int]
        UPSTREAM_PROXY_ID_FIELD_NUMBER: _ClassVar[int]
        deployment_id: str
        pool_id: str
        upstream_proxy_id: str
        def __init__(self, deployment_id: _Optional[str] = ..., pool_id: _Optional[str] = ..., upstream_proxy_id: _Optional[str] = ...) -> None: ...
    WORKER_ID_FIELD_NUMBER: _ClassVar[int]
    EXECUTOR_TYPE_FIELD_NUMBER: _ClassVar[int]
    PROTOCOL_MAJOR_FIELD_NUMBER: _ClassVar[int]
    PROTOCOL_MINOR_FIELD_NUMBER: _ClassVar[int]
    SOFTWARE_VERSION_FIELD_NUMBER: _ClassVar[int]
    ALLOWED_POOLS_FIELD_NUMBER: _ClassVar[int]
    TAGS_FIELD_NUMBER: _ClassVar[int]
    COUNTRIES_FIELD_NUMBER: _ClassVar[int]
    REGIONS_FIELD_NUMBER: _ClassVar[int]
    IP_TYPES_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_INGRESS_MODES_FIELD_NUMBER: _ClassVar[int]
    MAX_CONCURRENCY_FIELD_NUMBER: _ClassVar[int]
    INITIAL_DRAINING_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_FINGERPRINT_PROFILES_FIELD_NUMBER: _ClassVar[int]
    worker_id: str
    executor_type: ExecutorType
    protocol_major: int
    protocol_minor: int
    software_version: str
    allowed_pools: _containers.RepeatedCompositeFieldContainer[RegisterRequest.PoolRef]
    tags: _containers.RepeatedScalarFieldContainer[str]
    countries: _containers.RepeatedScalarFieldContainer[str]
    regions: _containers.RepeatedScalarFieldContainer[str]
    ip_types: _containers.RepeatedScalarFieldContainer[str]
    supported_ingress_modes: _containers.RepeatedScalarFieldContainer[IngressMode]
    max_concurrency: int
    initial_draining: bool
    supported_fingerprint_profiles: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, worker_id: _Optional[str] = ..., executor_type: _Optional[_Union[ExecutorType, str]] = ..., protocol_major: _Optional[int] = ..., protocol_minor: _Optional[int] = ..., software_version: _Optional[str] = ..., allowed_pools: _Optional[_Iterable[_Union[RegisterRequest.PoolRef, _Mapping]]] = ..., tags: _Optional[_Iterable[str]] = ..., countries: _Optional[_Iterable[str]] = ..., regions: _Optional[_Iterable[str]] = ..., ip_types: _Optional[_Iterable[str]] = ..., supported_ingress_modes: _Optional[_Iterable[_Union[IngressMode, str]]] = ..., max_concurrency: _Optional[int] = ..., initial_draining: _Optional[bool] = ..., supported_fingerprint_profiles: _Optional[_Iterable[str]] = ...) -> None: ...

class RegisterAck(_message.Message):
    __slots__ = ("success", "error_message")
    SUCCESS_FIELD_NUMBER: _ClassVar[int]
    ERROR_MESSAGE_FIELD_NUMBER: _ClassVar[int]
    success: RegisterAckSuccess
    error_message: str
    def __init__(self, success: _Optional[_Union[RegisterAckSuccess, _Mapping]] = ..., error_message: _Optional[str] = ...) -> None: ...

class RegisterAckSuccess(_message.Message):
    __slots__ = ("session_id",)
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    session_id: str
    def __init__(self, session_id: _Optional[str] = ...) -> None: ...

class HeartbeatRequest(_message.Message):
    __slots__ = ("worker_id", "session_id", "health", "reason", "active_requests", "max_concurrency", "available_capacity", "draining", "worker_timestamp_ms")
    WORKER_ID_FIELD_NUMBER: _ClassVar[int]
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    HEALTH_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    ACTIVE_REQUESTS_FIELD_NUMBER: _ClassVar[int]
    MAX_CONCURRENCY_FIELD_NUMBER: _ClassVar[int]
    AVAILABLE_CAPACITY_FIELD_NUMBER: _ClassVar[int]
    DRAINING_FIELD_NUMBER: _ClassVar[int]
    WORKER_TIMESTAMP_MS_FIELD_NUMBER: _ClassVar[int]
    worker_id: str
    session_id: str
    health: WorkerHealth
    reason: str
    active_requests: int
    max_concurrency: int
    available_capacity: int
    draining: bool
    worker_timestamp_ms: int
    def __init__(self, worker_id: _Optional[str] = ..., session_id: _Optional[str] = ..., health: _Optional[_Union[WorkerHealth, str]] = ..., reason: _Optional[str] = ..., active_requests: _Optional[int] = ..., max_concurrency: _Optional[int] = ..., available_capacity: _Optional[int] = ..., draining: _Optional[bool] = ..., worker_timestamp_ms: _Optional[int] = ...) -> None: ...

class HeartbeatAck(_message.Message):
    __slots__ = ("success", "error_message")
    SUCCESS_FIELD_NUMBER: _ClassVar[int]
    ERROR_MESSAGE_FIELD_NUMBER: _ClassVar[int]
    success: HeartbeatAckSuccess
    error_message: str
    def __init__(self, success: _Optional[_Union[HeartbeatAckSuccess, _Mapping]] = ..., error_message: _Optional[str] = ...) -> None: ...

class HeartbeatAckSuccess(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class RuntimeConfigSnapshot(_message.Message):
    __slots__ = ("config_version", "worker_settings")
    CONFIG_VERSION_FIELD_NUMBER: _ClassVar[int]
    WORKER_SETTINGS_FIELD_NUMBER: _ClassVar[int]
    config_version: int
    worker_settings: _containers.RepeatedCompositeFieldContainer[RuntimeWorkerSetting]
    def __init__(self, config_version: _Optional[int] = ..., worker_settings: _Optional[_Iterable[_Union[RuntimeWorkerSetting, _Mapping]]] = ...) -> None: ...

class RuntimeWorkerSetting(_message.Message):
    __slots__ = ("worker_id", "enabled", "draining")
    WORKER_ID_FIELD_NUMBER: _ClassVar[int]
    ENABLED_FIELD_NUMBER: _ClassVar[int]
    DRAINING_FIELD_NUMBER: _ClassVar[int]
    worker_id: str
    enabled: bool
    draining: bool
    def __init__(self, worker_id: _Optional[str] = ..., enabled: _Optional[bool] = ..., draining: _Optional[bool] = ...) -> None: ...

class RuntimeConfigAck(_message.Message):
    __slots__ = ("worker_id", "config_version", "status")
    WORKER_ID_FIELD_NUMBER: _ClassVar[int]
    CONFIG_VERSION_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    worker_id: str
    config_version: int
    status: str
    def __init__(self, worker_id: _Optional[str] = ..., config_version: _Optional[int] = ..., status: _Optional[str] = ...) -> None: ...

class AssignRequest(_message.Message):
    __slots__ = ("mode", "deadline_unix_ms", "expected_upload_bytes", "selected_route_id", "selected_pool_id", "selected_executor_id", "replayable", "attempt", "policy_version", "initial_upload_credit_bytes", "initial_download_credit_bytes", "max_inflight_upload_bytes", "max_inflight_download_bytes")
    MODE_FIELD_NUMBER: _ClassVar[int]
    DEADLINE_UNIX_MS_FIELD_NUMBER: _ClassVar[int]
    EXPECTED_UPLOAD_BYTES_FIELD_NUMBER: _ClassVar[int]
    SELECTED_ROUTE_ID_FIELD_NUMBER: _ClassVar[int]
    SELECTED_POOL_ID_FIELD_NUMBER: _ClassVar[int]
    SELECTED_EXECUTOR_ID_FIELD_NUMBER: _ClassVar[int]
    REPLAYABLE_FIELD_NUMBER: _ClassVar[int]
    ATTEMPT_FIELD_NUMBER: _ClassVar[int]
    POLICY_VERSION_FIELD_NUMBER: _ClassVar[int]
    INITIAL_UPLOAD_CREDIT_BYTES_FIELD_NUMBER: _ClassVar[int]
    INITIAL_DOWNLOAD_CREDIT_BYTES_FIELD_NUMBER: _ClassVar[int]
    MAX_INFLIGHT_UPLOAD_BYTES_FIELD_NUMBER: _ClassVar[int]
    MAX_INFLIGHT_DOWNLOAD_BYTES_FIELD_NUMBER: _ClassVar[int]
    mode: RequestMode
    deadline_unix_ms: int
    expected_upload_bytes: int
    selected_route_id: str
    selected_pool_id: str
    selected_executor_id: str
    replayable: bool
    attempt: int
    policy_version: str
    initial_upload_credit_bytes: int
    initial_download_credit_bytes: int
    max_inflight_upload_bytes: int
    max_inflight_download_bytes: int
    def __init__(self, mode: _Optional[_Union[RequestMode, str]] = ..., deadline_unix_ms: _Optional[int] = ..., expected_upload_bytes: _Optional[int] = ..., selected_route_id: _Optional[str] = ..., selected_pool_id: _Optional[str] = ..., selected_executor_id: _Optional[str] = ..., replayable: _Optional[bool] = ..., attempt: _Optional[int] = ..., policy_version: _Optional[str] = ..., initial_upload_credit_bytes: _Optional[int] = ..., initial_download_credit_bytes: _Optional[int] = ..., max_inflight_upload_bytes: _Optional[int] = ..., max_inflight_download_bytes: _Optional[int] = ...) -> None: ...

class AssignAck(_message.Message):
    __slots__ = ("code",)
    CODE_FIELD_NUMBER: _ClassVar[int]
    code: AssignAckCode
    def __init__(self, code: _Optional[_Union[AssignAckCode, str]] = ...) -> None: ...

class StreamFrame(_message.Message):
    __slots__ = ("stream_seq", "attempt", "request_start", "outbound_start", "response_start", "data", "credit", "body_ref", "cancel", "error", "trailers", "end", "cancelled")
    STREAM_SEQ_FIELD_NUMBER: _ClassVar[int]
    ATTEMPT_FIELD_NUMBER: _ClassVar[int]
    REQUEST_START_FIELD_NUMBER: _ClassVar[int]
    OUTBOUND_START_FIELD_NUMBER: _ClassVar[int]
    RESPONSE_START_FIELD_NUMBER: _ClassVar[int]
    DATA_FIELD_NUMBER: _ClassVar[int]
    CREDIT_FIELD_NUMBER: _ClassVar[int]
    BODY_REF_FIELD_NUMBER: _ClassVar[int]
    CANCEL_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    TRAILERS_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    CANCELLED_FIELD_NUMBER: _ClassVar[int]
    stream_seq: int
    attempt: int
    request_start: RequestStart
    outbound_start: OutboundStartFrame
    response_start: ResponseStart
    data: DataFrame
    credit: CreditFrame
    body_ref: BodyRefFrame
    cancel: CancelFrame
    error: ErrorFrame
    trailers: TrailersFrame
    end: EndFrame
    cancelled: CancelledFrame
    def __init__(self, stream_seq: _Optional[int] = ..., attempt: _Optional[int] = ..., request_start: _Optional[_Union[RequestStart, _Mapping]] = ..., outbound_start: _Optional[_Union[OutboundStartFrame, _Mapping]] = ..., response_start: _Optional[_Union[ResponseStart, _Mapping]] = ..., data: _Optional[_Union[DataFrame, _Mapping]] = ..., credit: _Optional[_Union[CreditFrame, _Mapping]] = ..., body_ref: _Optional[_Union[BodyRefFrame, _Mapping]] = ..., cancel: _Optional[_Union[CancelFrame, _Mapping]] = ..., error: _Optional[_Union[ErrorFrame, _Mapping]] = ..., trailers: _Optional[_Union[TrailersFrame, _Mapping]] = ..., end: _Optional[_Union[EndFrame, _Mapping]] = ..., cancelled: _Optional[_Union[CancelledFrame, _Mapping]] = ...) -> None: ...

class Header(_message.Message):
    __slots__ = ("name", "value")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    name: str
    value: bytes
    def __init__(self, name: _Optional[str] = ..., value: _Optional[bytes] = ...) -> None: ...

class DataFrame(_message.Message):
    __slots__ = ("offset", "data")
    OFFSET_FIELD_NUMBER: _ClassVar[int]
    DATA_FIELD_NUMBER: _ClassVar[int]
    offset: int
    data: bytes
    def __init__(self, offset: _Optional[int] = ..., data: _Optional[bytes] = ...) -> None: ...

class CreditFrame(_message.Message):
    __slots__ = ("upload_credit_bytes", "download_credit_bytes")
    UPLOAD_CREDIT_BYTES_FIELD_NUMBER: _ClassVar[int]
    DOWNLOAD_CREDIT_BYTES_FIELD_NUMBER: _ClassVar[int]
    upload_credit_bytes: int
    download_credit_bytes: int
    def __init__(self, upload_credit_bytes: _Optional[int] = ..., download_credit_bytes: _Optional[int] = ...) -> None: ...

class ErrorFrame(_message.Message):
    __slots__ = ("code", "message", "upstream_status", "timeout_type", "details", "fact", "retry")
    class DetailsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    UPSTREAM_STATUS_FIELD_NUMBER: _ClassVar[int]
    TIMEOUT_TYPE_FIELD_NUMBER: _ClassVar[int]
    DETAILS_FIELD_NUMBER: _ClassVar[int]
    FACT_FIELD_NUMBER: _ClassVar[int]
    RETRY_FIELD_NUMBER: _ClassVar[int]
    code: ErrorCode
    message: str
    upstream_status: int
    timeout_type: TimeoutType
    details: _containers.ScalarMap[str, str]
    fact: str
    retry: RetryInfo
    def __init__(self, code: _Optional[_Union[ErrorCode, str]] = ..., message: _Optional[str] = ..., upstream_status: _Optional[int] = ..., timeout_type: _Optional[_Union[TimeoutType, str]] = ..., details: _Optional[_Mapping[str, str]] = ..., fact: _Optional[str] = ..., retry: _Optional[_Union[RetryInfo, _Mapping]] = ...) -> None: ...

class RetryInfo(_message.Message):
    __slots__ = ("retry_after_ms",)
    RETRY_AFTER_MS_FIELD_NUMBER: _ClassVar[int]
    retry_after_ms: int
    def __init__(self, retry_after_ms: _Optional[int] = ...) -> None: ...

class EndFrame(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class CancelFrame(_message.Message):
    __slots__ = ("reason",)
    REASON_FIELD_NUMBER: _ClassVar[int]
    reason: str
    def __init__(self, reason: _Optional[str] = ...) -> None: ...

class CancelledFrame(_message.Message):
    __slots__ = ("reason",)
    REASON_FIELD_NUMBER: _ClassVar[int]
    reason: str
    def __init__(self, reason: _Optional[str] = ...) -> None: ...

class TrailersFrame(_message.Message):
    __slots__ = ("headers",)
    HEADERS_FIELD_NUMBER: _ClassVar[int]
    headers: _containers.RepeatedCompositeFieldContainer[Header]
    def __init__(self, headers: _Optional[_Iterable[_Union[Header, _Mapping]]] = ...) -> None: ...

class InjectionOperation(_message.Message):
    __slots__ = ("op", "header_name", "value")
    OP_FIELD_NUMBER: _ClassVar[int]
    HEADER_NAME_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    op: InjectionOperationType
    header_name: str
    value: bytes
    def __init__(self, op: _Optional[_Union[InjectionOperationType, str]] = ..., header_name: _Optional[str] = ..., value: _Optional[bytes] = ...) -> None: ...

class DestinationPolicy(_message.Message):
    __slots__ = ("allow_private_ranges", "allow_loopback", "allow_link_local", "allow_multicast", "allow_metadata_ips", "denied_cidrs", "allowed_cidrs", "denied_host_suffixes", "denied_cname_suffixes", "sni_host_mismatch_policy", "redirect_policy", "policy_version", "resolution_mode")
    ALLOW_PRIVATE_RANGES_FIELD_NUMBER: _ClassVar[int]
    ALLOW_LOOPBACK_FIELD_NUMBER: _ClassVar[int]
    ALLOW_LINK_LOCAL_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MULTICAST_FIELD_NUMBER: _ClassVar[int]
    ALLOW_METADATA_IPS_FIELD_NUMBER: _ClassVar[int]
    DENIED_CIDRS_FIELD_NUMBER: _ClassVar[int]
    ALLOWED_CIDRS_FIELD_NUMBER: _ClassVar[int]
    DENIED_HOST_SUFFIXES_FIELD_NUMBER: _ClassVar[int]
    DENIED_CNAME_SUFFIXES_FIELD_NUMBER: _ClassVar[int]
    SNI_HOST_MISMATCH_POLICY_FIELD_NUMBER: _ClassVar[int]
    REDIRECT_POLICY_FIELD_NUMBER: _ClassVar[int]
    POLICY_VERSION_FIELD_NUMBER: _ClassVar[int]
    RESOLUTION_MODE_FIELD_NUMBER: _ClassVar[int]
    allow_private_ranges: bool
    allow_loopback: bool
    allow_link_local: bool
    allow_multicast: bool
    allow_metadata_ips: bool
    denied_cidrs: _containers.RepeatedScalarFieldContainer[str]
    allowed_cidrs: _containers.RepeatedScalarFieldContainer[str]
    denied_host_suffixes: _containers.RepeatedScalarFieldContainer[str]
    denied_cname_suffixes: _containers.RepeatedScalarFieldContainer[str]
    sni_host_mismatch_policy: SniHostMismatchPolicy
    redirect_policy: RedirectPolicy
    policy_version: str
    resolution_mode: DestinationResolutionMode
    def __init__(self, allow_private_ranges: _Optional[bool] = ..., allow_loopback: _Optional[bool] = ..., allow_link_local: _Optional[bool] = ..., allow_multicast: _Optional[bool] = ..., allow_metadata_ips: _Optional[bool] = ..., denied_cidrs: _Optional[_Iterable[str]] = ..., allowed_cidrs: _Optional[_Iterable[str]] = ..., denied_host_suffixes: _Optional[_Iterable[str]] = ..., denied_cname_suffixes: _Optional[_Iterable[str]] = ..., sni_host_mismatch_policy: _Optional[_Union[SniHostMismatchPolicy, str]] = ..., redirect_policy: _Optional[_Union[RedirectPolicy, str]] = ..., policy_version: _Optional[str] = ..., resolution_mode: _Optional[_Union[DestinationResolutionMode, str]] = ...) -> None: ...

class BodyRefFrame(_message.Message):
    __slots__ = ("s3", "expected_size_bytes", "sha256_hex")
    S3_FIELD_NUMBER: _ClassVar[int]
    EXPECTED_SIZE_BYTES_FIELD_NUMBER: _ClassVar[int]
    SHA256_HEX_FIELD_NUMBER: _ClassVar[int]
    s3: S3BodyRef
    expected_size_bytes: int
    sha256_hex: str
    def __init__(self, s3: _Optional[_Union[S3BodyRef, _Mapping]] = ..., expected_size_bytes: _Optional[int] = ..., sha256_hex: _Optional[str] = ...) -> None: ...

class S3BodyRef(_message.Message):
    __slots__ = ("object_key", "signed_url", "expires_unix_ms")
    OBJECT_KEY_FIELD_NUMBER: _ClassVar[int]
    SIGNED_URL_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_UNIX_MS_FIELD_NUMBER: _ClassVar[int]
    object_key: str
    signed_url: str
    expires_unix_ms: int
    def __init__(self, object_key: _Optional[str] = ..., signed_url: _Optional[str] = ..., expires_unix_ms: _Optional[int] = ...) -> None: ...

class UpstreamProxyInstruction(_message.Message):
    __slots__ = ("upstream_proxy_id", "provider_session_id", "country", "region", "ip_type")
    UPSTREAM_PROXY_ID_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    COUNTRY_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    IP_TYPE_FIELD_NUMBER: _ClassVar[int]
    upstream_proxy_id: str
    provider_session_id: str
    country: str
    region: str
    ip_type: str
    def __init__(self, upstream_proxy_id: _Optional[str] = ..., provider_session_id: _Optional[str] = ..., country: _Optional[str] = ..., region: _Optional[str] = ..., ip_type: _Optional[str] = ...) -> None: ...

class RequestStart(_message.Message):
    __slots__ = ("mode", "method", "url", "headers", "routing_metadata", "selected_route_id", "selected_pool_id", "deadline_unix_ms", "replayable", "payload_capture_decision", "fingerprint_instruction", "injection_operations", "redirect_policy", "destination_policy", "policy_version", "upstream_proxy")
    class RoutingMetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    MODE_FIELD_NUMBER: _ClassVar[int]
    METHOD_FIELD_NUMBER: _ClassVar[int]
    URL_FIELD_NUMBER: _ClassVar[int]
    HEADERS_FIELD_NUMBER: _ClassVar[int]
    ROUTING_METADATA_FIELD_NUMBER: _ClassVar[int]
    SELECTED_ROUTE_ID_FIELD_NUMBER: _ClassVar[int]
    SELECTED_POOL_ID_FIELD_NUMBER: _ClassVar[int]
    DEADLINE_UNIX_MS_FIELD_NUMBER: _ClassVar[int]
    REPLAYABLE_FIELD_NUMBER: _ClassVar[int]
    PAYLOAD_CAPTURE_DECISION_FIELD_NUMBER: _ClassVar[int]
    FINGERPRINT_INSTRUCTION_FIELD_NUMBER: _ClassVar[int]
    INJECTION_OPERATIONS_FIELD_NUMBER: _ClassVar[int]
    REDIRECT_POLICY_FIELD_NUMBER: _ClassVar[int]
    DESTINATION_POLICY_FIELD_NUMBER: _ClassVar[int]
    POLICY_VERSION_FIELD_NUMBER: _ClassVar[int]
    UPSTREAM_PROXY_FIELD_NUMBER: _ClassVar[int]
    mode: RequestMode
    method: str
    url: str
    headers: _containers.RepeatedCompositeFieldContainer[Header]
    routing_metadata: _containers.ScalarMap[str, str]
    selected_route_id: str
    selected_pool_id: str
    deadline_unix_ms: int
    replayable: bool
    payload_capture_decision: PayloadCaptureDecision
    fingerprint_instruction: FingerprintInstruction
    injection_operations: _containers.RepeatedCompositeFieldContainer[InjectionOperation]
    redirect_policy: RedirectPolicy
    destination_policy: DestinationPolicy
    policy_version: str
    upstream_proxy: UpstreamProxyInstruction
    def __init__(self, mode: _Optional[_Union[RequestMode, str]] = ..., method: _Optional[str] = ..., url: _Optional[str] = ..., headers: _Optional[_Iterable[_Union[Header, _Mapping]]] = ..., routing_metadata: _Optional[_Mapping[str, str]] = ..., selected_route_id: _Optional[str] = ..., selected_pool_id: _Optional[str] = ..., deadline_unix_ms: _Optional[int] = ..., replayable: _Optional[bool] = ..., payload_capture_decision: _Optional[_Union[PayloadCaptureDecision, str]] = ..., fingerprint_instruction: _Optional[_Union[FingerprintInstruction, _Mapping]] = ..., injection_operations: _Optional[_Iterable[_Union[InjectionOperation, _Mapping]]] = ..., redirect_policy: _Optional[_Union[RedirectPolicy, str]] = ..., destination_policy: _Optional[_Union[DestinationPolicy, _Mapping]] = ..., policy_version: _Optional[str] = ..., upstream_proxy: _Optional[_Union[UpstreamProxyInstruction, _Mapping]] = ...) -> None: ...

class FingerprintInstruction(_message.Message):
    __slots__ = ("profile_name",)
    PROFILE_NAME_FIELD_NUMBER: _ClassVar[int]
    profile_name: str
    def __init__(self, profile_name: _Optional[str] = ...) -> None: ...

class OutboundStartFrame(_message.Message):
    __slots__ = ("target_host", "target_port", "upstream_proxy_id", "attempt", "worker_timestamp_ms", "executed_fingerprint_profile")
    TARGET_HOST_FIELD_NUMBER: _ClassVar[int]
    TARGET_PORT_FIELD_NUMBER: _ClassVar[int]
    UPSTREAM_PROXY_ID_FIELD_NUMBER: _ClassVar[int]
    ATTEMPT_FIELD_NUMBER: _ClassVar[int]
    WORKER_TIMESTAMP_MS_FIELD_NUMBER: _ClassVar[int]
    EXECUTED_FINGERPRINT_PROFILE_FIELD_NUMBER: _ClassVar[int]
    target_host: str
    target_port: int
    upstream_proxy_id: str
    attempt: int
    worker_timestamp_ms: int
    executed_fingerprint_profile: str
    def __init__(self, target_host: _Optional[str] = ..., target_port: _Optional[int] = ..., upstream_proxy_id: _Optional[str] = ..., attempt: _Optional[int] = ..., worker_timestamp_ms: _Optional[int] = ..., executed_fingerprint_profile: _Optional[str] = ...) -> None: ...

class ResponseStart(_message.Message):
    __slots__ = ("status", "headers")
    STATUS_FIELD_NUMBER: _ClassVar[int]
    HEADERS_FIELD_NUMBER: _ClassVar[int]
    status: int
    headers: _containers.RepeatedCompositeFieldContainer[Header]
    def __init__(self, status: _Optional[int] = ..., headers: _Optional[_Iterable[_Union[Header, _Mapping]]] = ...) -> None: ...
