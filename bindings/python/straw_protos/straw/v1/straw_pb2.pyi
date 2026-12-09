from straw_protos.straw.v1 import enums_pb2 as _enums_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class StreamFrame(_message.Message):
    __slots__ = ("stream_seq", "request_start", "outbound_start", "response_start", "data", "credit", "body_ref", "cancel", "error", "trailers", "end", "cancelled")
    STREAM_SEQ_FIELD_NUMBER: _ClassVar[int]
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
    def __init__(self, stream_seq: _Optional[int] = ..., request_start: _Optional[_Union[RequestStart, _Mapping]] = ..., outbound_start: _Optional[_Union[OutboundStartFrame, _Mapping]] = ..., response_start: _Optional[_Union[ResponseStart, _Mapping]] = ..., data: _Optional[_Union[DataFrame, _Mapping]] = ..., credit: _Optional[_Union[CreditFrame, _Mapping]] = ..., body_ref: _Optional[_Union[BodyRefFrame, _Mapping]] = ..., cancel: _Optional[_Union[CancelFrame, _Mapping]] = ..., error: _Optional[_Union[ErrorFrame, _Mapping]] = ..., trailers: _Optional[_Union[TrailersFrame, _Mapping]] = ..., end: _Optional[_Union[EndFrame, _Mapping]] = ..., cancelled: _Optional[_Union[CancelledFrame, _Mapping]] = ...) -> None: ...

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
    code: _enums_pb2.ErrorCode
    message: str
    upstream_status: int
    timeout_type: _enums_pb2.TimeoutType
    details: _containers.ScalarMap[str, str]
    fact: str
    retry: RetryInfo
    def __init__(self, code: _Optional[_Union[_enums_pb2.ErrorCode, str]] = ..., message: _Optional[str] = ..., upstream_status: _Optional[int] = ..., timeout_type: _Optional[_Union[_enums_pb2.TimeoutType, str]] = ..., details: _Optional[_Mapping[str, str]] = ..., fact: _Optional[str] = ..., retry: _Optional[_Union[RetryInfo, _Mapping]] = ...) -> None: ...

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
    op: _enums_pb2.InjectionOperationType
    header_name: str
    value: bytes
    def __init__(self, op: _Optional[_Union[_enums_pb2.InjectionOperationType, str]] = ..., header_name: _Optional[str] = ..., value: _Optional[bytes] = ...) -> None: ...

class DestinationPolicy(_message.Message):
    __slots__ = ("allow_private_ranges", "allow_loopback", "allow_link_local", "allow_multicast", "allow_metadata_ips", "denied_cidrs", "allowed_cidrs", "denied_host_suffixes", "denied_cname_suffixes", "resolution_mode")
    ALLOW_PRIVATE_RANGES_FIELD_NUMBER: _ClassVar[int]
    ALLOW_LOOPBACK_FIELD_NUMBER: _ClassVar[int]
    ALLOW_LINK_LOCAL_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MULTICAST_FIELD_NUMBER: _ClassVar[int]
    ALLOW_METADATA_IPS_FIELD_NUMBER: _ClassVar[int]
    DENIED_CIDRS_FIELD_NUMBER: _ClassVar[int]
    ALLOWED_CIDRS_FIELD_NUMBER: _ClassVar[int]
    DENIED_HOST_SUFFIXES_FIELD_NUMBER: _ClassVar[int]
    DENIED_CNAME_SUFFIXES_FIELD_NUMBER: _ClassVar[int]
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
    resolution_mode: _enums_pb2.DestinationResolutionMode
    def __init__(self, allow_private_ranges: _Optional[bool] = ..., allow_loopback: _Optional[bool] = ..., allow_link_local: _Optional[bool] = ..., allow_multicast: _Optional[bool] = ..., allow_metadata_ips: _Optional[bool] = ..., denied_cidrs: _Optional[_Iterable[str]] = ..., allowed_cidrs: _Optional[_Iterable[str]] = ..., denied_host_suffixes: _Optional[_Iterable[str]] = ..., denied_cname_suffixes: _Optional[_Iterable[str]] = ..., resolution_mode: _Optional[_Union[_enums_pb2.DestinationResolutionMode, str]] = ...) -> None: ...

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
    __slots__ = ("method", "url", "headers", "selected_pool_id", "replayable", "fingerprint_instruction", "injection_operations", "destination_policy", "upstream_proxy")
    METHOD_FIELD_NUMBER: _ClassVar[int]
    URL_FIELD_NUMBER: _ClassVar[int]
    HEADERS_FIELD_NUMBER: _ClassVar[int]
    SELECTED_POOL_ID_FIELD_NUMBER: _ClassVar[int]
    REPLAYABLE_FIELD_NUMBER: _ClassVar[int]
    FINGERPRINT_INSTRUCTION_FIELD_NUMBER: _ClassVar[int]
    INJECTION_OPERATIONS_FIELD_NUMBER: _ClassVar[int]
    DESTINATION_POLICY_FIELD_NUMBER: _ClassVar[int]
    UPSTREAM_PROXY_FIELD_NUMBER: _ClassVar[int]
    method: str
    url: str
    headers: _containers.RepeatedCompositeFieldContainer[Header]
    selected_pool_id: str
    replayable: bool
    fingerprint_instruction: FingerprintInstruction
    injection_operations: _containers.RepeatedCompositeFieldContainer[InjectionOperation]
    destination_policy: DestinationPolicy
    upstream_proxy: UpstreamProxyInstruction
    def __init__(self, method: _Optional[str] = ..., url: _Optional[str] = ..., headers: _Optional[_Iterable[_Union[Header, _Mapping]]] = ..., selected_pool_id: _Optional[str] = ..., replayable: _Optional[bool] = ..., fingerprint_instruction: _Optional[_Union[FingerprintInstruction, _Mapping]] = ..., injection_operations: _Optional[_Iterable[_Union[InjectionOperation, _Mapping]]] = ..., destination_policy: _Optional[_Union[DestinationPolicy, _Mapping]] = ..., upstream_proxy: _Optional[_Union[UpstreamProxyInstruction, _Mapping]] = ...) -> None: ...

class FingerprintInstruction(_message.Message):
    __slots__ = ("profile_name",)
    PROFILE_NAME_FIELD_NUMBER: _ClassVar[int]
    profile_name: str
    def __init__(self, profile_name: _Optional[str] = ...) -> None: ...

class OutboundStartFrame(_message.Message):
    __slots__ = ("target_host", "target_port", "upstream_proxy_id", "executed_fingerprint_profile")
    TARGET_HOST_FIELD_NUMBER: _ClassVar[int]
    TARGET_PORT_FIELD_NUMBER: _ClassVar[int]
    UPSTREAM_PROXY_ID_FIELD_NUMBER: _ClassVar[int]
    EXECUTED_FINGERPRINT_PROFILE_FIELD_NUMBER: _ClassVar[int]
    target_host: str
    target_port: int
    upstream_proxy_id: str
    executed_fingerprint_profile: str
    def __init__(self, target_host: _Optional[str] = ..., target_port: _Optional[int] = ..., upstream_proxy_id: _Optional[str] = ..., executed_fingerprint_profile: _Optional[str] = ...) -> None: ...

class ResponseStart(_message.Message):
    __slots__ = ("status", "headers")
    STATUS_FIELD_NUMBER: _ClassVar[int]
    HEADERS_FIELD_NUMBER: _ClassVar[int]
    status: int
    headers: _containers.RepeatedCompositeFieldContainer[Header]
    def __init__(self, status: _Optional[int] = ..., headers: _Optional[_Iterable[_Union[Header, _Mapping]]] = ...) -> None: ...
