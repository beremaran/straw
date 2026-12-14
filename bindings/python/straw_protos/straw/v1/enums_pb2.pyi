from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from typing import ClassVar as _ClassVar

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
    ASSIGN_ACK_CODE_ACCEPTED: _ClassVar[AssignAckCode]
    ASSIGN_ACK_CODE_REJECTED_CAPACITY: _ClassVar[AssignAckCode]
    ASSIGN_ACK_CODE_REJECTED_DRAINING: _ClassVar[AssignAckCode]
    ASSIGN_ACK_CODE_REJECTED_UNSUPPORTED: _ClassVar[AssignAckCode]
    ASSIGN_ACK_CODE_REJECTED_ERROR: _ClassVar[AssignAckCode]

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

class DestinationResolutionMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    DESTINATION_RESOLUTION_MODE_UNSPECIFIED: _ClassVar[DestinationResolutionMode]
    DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL: _ClassVar[DestinationResolutionMode]
    DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE: _ClassVar[DestinationResolutionMode]
    DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED: _ClassVar[DestinationResolutionMode]

class RuntimeConfigAckStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RUNTIME_CONFIG_ACK_STATUS_UNSPECIFIED: _ClassVar[RuntimeConfigAckStatus]
    RUNTIME_CONFIG_ACK_STATUS_APPLIED: _ClassVar[RuntimeConfigAckStatus]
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
ASSIGN_ACK_CODE_ACCEPTED: AssignAckCode
ASSIGN_ACK_CODE_REJECTED_CAPACITY: AssignAckCode
ASSIGN_ACK_CODE_REJECTED_DRAINING: AssignAckCode
ASSIGN_ACK_CODE_REJECTED_UNSUPPORTED: AssignAckCode
ASSIGN_ACK_CODE_REJECTED_ERROR: AssignAckCode
REQUEST_MODE_UNSPECIFIED: RequestMode
REQUEST_MODE_DECODED_HTTP: RequestMode
REQUEST_MODE_RAW_TUNNEL: RequestMode
EXECUTOR_TYPE_UNSPECIFIED: ExecutorType
EXECUTOR_TYPE_EGRESS: ExecutorType
INGRESS_MODE_UNSPECIFIED: IngressMode
INGRESS_MODE_REST: IngressMode
INGRESS_MODE_HTTP_PROXY: IngressMode
INGRESS_MODE_CONNECT: IngressMode
INJECTION_OPERATION_TYPE_UNSPECIFIED: InjectionOperationType
INJECTION_OPERATION_TYPE_SET: InjectionOperationType
INJECTION_OPERATION_TYPE_APPEND: InjectionOperationType
INJECTION_OPERATION_TYPE_REMOVE: InjectionOperationType
WORKER_HEALTH_UNSPECIFIED: WorkerHealth
WORKER_HEALTH_READY: WorkerHealth
DESTINATION_RESOLUTION_MODE_UNSPECIFIED: DestinationResolutionMode
DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL: DestinationResolutionMode
DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE: DestinationResolutionMode
DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED: DestinationResolutionMode
RUNTIME_CONFIG_ACK_STATUS_UNSPECIFIED: RuntimeConfigAckStatus
RUNTIME_CONFIG_ACK_STATUS_APPLIED: RuntimeConfigAckStatus
