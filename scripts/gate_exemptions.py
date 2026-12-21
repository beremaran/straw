COMMENT_EXEMPT_PREFIXES = (
    "server/internal/netpolicy/",
    "server/internal/control/destination_policy",
    "server/internal/egress/profilecatalog/",
)

COMMENT_EXEMPT_PATHS = frozenset({"server/internal/egress/executor_dial.go"})


def is_comment_exempt(path):
    return path in COMMENT_EXEMPT_PATHS or path.startswith(COMMENT_EXEMPT_PREFIXES)
