from straw_protos.straw.v1 import enums_pb2 as _enums_pb2
from straw_protos.straw.v1 import straw_pb2 as _straw_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class Envelope(_message.Message):
    __slots__ = ("request_id", "deployment_id", "trace_id", "deadline_unix_ms", "protocol_major", "protocol_minor", "attempt", "register_request", "register_ack", "heartbeat_request", "heartbeat_ack", "assign_request", "assign_ack", "stream_frame")
    REQUEST_ID_FIELD_NUMBER: _ClassVar[int]
    DEPLOYMENT_ID_FIELD_NUMBER: _ClassVar[int]
    TRACE_ID_FIELD_NUMBER: _ClassVar[int]
    DEADLINE_UNIX_MS_FIELD_NUMBER: _ClassVar[int]
    PROTOCOL_MAJOR_FIELD_NUMBER: _ClassVar[int]
    PROTOCOL_MINOR_FIELD_NUMBER: _ClassVar[int]
    ATTEMPT_FIELD_NUMBER: _ClassVar[int]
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
    register_request: RegisterRequest
    register_ack: RegisterAck
    heartbeat_request: HeartbeatRequest
    heartbeat_ack: HeartbeatAck
    assign_request: AssignRequest
    assign_ack: AssignAck
    stream_frame: _straw_pb2.StreamFrame
    def __init__(self, request_id: _Optional[str] = ..., deployment_id: _Optional[str] = ..., trace_id: _Optional[str] = ..., deadline_unix_ms: _Optional[int] = ..., protocol_major: _Optional[int] = ..., protocol_minor: _Optional[int] = ..., attempt: _Optional[int] = ..., register_request: _Optional[_Union[RegisterRequest, _Mapping]] = ..., register_ack: _Optional[_Union[RegisterAck, _Mapping]] = ..., heartbeat_request: _Optional[_Union[HeartbeatRequest, _Mapping]] = ..., heartbeat_ack: _Optional[_Union[HeartbeatAck, _Mapping]] = ..., assign_request: _Optional[_Union[AssignRequest, _Mapping]] = ..., assign_ack: _Optional[_Union[AssignAck, _Mapping]] = ..., stream_frame: _Optional[_Union[_straw_pb2.StreamFrame, _Mapping]] = ...) -> None: ...

class RegisterRequest(_message.Message):
    __slots__ = ("worker_id", "executor_type", "allowed_pools", "tags", "countries", "regions", "ip_types", "supported_ingress_modes", "max_concurrency", "initial_draining", "supported_fingerprint_profiles")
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
    executor_type: _enums_pb2.ExecutorType
    allowed_pools: _containers.RepeatedCompositeFieldContainer[RegisterRequest.PoolRef]
    tags: _containers.RepeatedScalarFieldContainer[str]
    countries: _containers.RepeatedScalarFieldContainer[str]
    regions: _containers.RepeatedScalarFieldContainer[str]
    ip_types: _containers.RepeatedScalarFieldContainer[str]
    supported_ingress_modes: _containers.RepeatedScalarFieldContainer[_enums_pb2.IngressMode]
    max_concurrency: int
    initial_draining: bool
    supported_fingerprint_profiles: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, worker_id: _Optional[str] = ..., executor_type: _Optional[_Union[_enums_pb2.ExecutorType, str]] = ..., allowed_pools: _Optional[_Iterable[_Union[RegisterRequest.PoolRef, _Mapping]]] = ..., tags: _Optional[_Iterable[str]] = ..., countries: _Optional[_Iterable[str]] = ..., regions: _Optional[_Iterable[str]] = ..., ip_types: _Optional[_Iterable[str]] = ..., supported_ingress_modes: _Optional[_Iterable[_Union[_enums_pb2.IngressMode, str]]] = ..., max_concurrency: _Optional[int] = ..., initial_draining: _Optional[bool] = ..., supported_fingerprint_profiles: _Optional[_Iterable[str]] = ...) -> None: ...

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
    __slots__ = ("worker_id", "session_id", "health", "active_requests", "max_concurrency", "available_capacity", "draining")
    WORKER_ID_FIELD_NUMBER: _ClassVar[int]
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    HEALTH_FIELD_NUMBER: _ClassVar[int]
    ACTIVE_REQUESTS_FIELD_NUMBER: _ClassVar[int]
    MAX_CONCURRENCY_FIELD_NUMBER: _ClassVar[int]
    AVAILABLE_CAPACITY_FIELD_NUMBER: _ClassVar[int]
    DRAINING_FIELD_NUMBER: _ClassVar[int]
    worker_id: str
    session_id: str
    health: _enums_pb2.WorkerHealth
    active_requests: int
    max_concurrency: int
    available_capacity: int
    draining: bool
    def __init__(self, worker_id: _Optional[str] = ..., session_id: _Optional[str] = ..., health: _Optional[_Union[_enums_pb2.WorkerHealth, str]] = ..., active_requests: _Optional[int] = ..., max_concurrency: _Optional[int] = ..., available_capacity: _Optional[int] = ..., draining: _Optional[bool] = ...) -> None: ...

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
    __slots__ = ("worker_id", "config_version", "ack_status")
    WORKER_ID_FIELD_NUMBER: _ClassVar[int]
    CONFIG_VERSION_FIELD_NUMBER: _ClassVar[int]
    ACK_STATUS_FIELD_NUMBER: _ClassVar[int]
    worker_id: str
    config_version: int
    ack_status: _enums_pb2.RuntimeConfigAckStatus
    def __init__(self, worker_id: _Optional[str] = ..., config_version: _Optional[int] = ..., ack_status: _Optional[_Union[_enums_pb2.RuntimeConfigAckStatus, str]] = ...) -> None: ...

class AssignRequest(_message.Message):
    __slots__ = ("mode", "expected_upload_bytes", "initial_upload_credit_bytes", "initial_download_credit_bytes")
    MODE_FIELD_NUMBER: _ClassVar[int]
    EXPECTED_UPLOAD_BYTES_FIELD_NUMBER: _ClassVar[int]
    INITIAL_UPLOAD_CREDIT_BYTES_FIELD_NUMBER: _ClassVar[int]
    INITIAL_DOWNLOAD_CREDIT_BYTES_FIELD_NUMBER: _ClassVar[int]
    mode: _enums_pb2.RequestMode
    expected_upload_bytes: int
    initial_upload_credit_bytes: int
    initial_download_credit_bytes: int
    def __init__(self, mode: _Optional[_Union[_enums_pb2.RequestMode, str]] = ..., expected_upload_bytes: _Optional[int] = ..., initial_upload_credit_bytes: _Optional[int] = ..., initial_download_credit_bytes: _Optional[int] = ...) -> None: ...

class AssignAck(_message.Message):
    __slots__ = ("code",)
    CODE_FIELD_NUMBER: _ClassVar[int]
    code: _enums_pb2.AssignAckCode
    def __init__(self, code: _Optional[_Union[_enums_pb2.AssignAckCode, str]] = ...) -> None: ...
