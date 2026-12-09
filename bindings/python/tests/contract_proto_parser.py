import re

IDENT_RE = re.compile(r"[A-Za-z0-9_]+")


def _skip_comment(src, i):
    if src[i + 1] == "/":
        end = src.find("\n", i)
        return len(src) if end < 0 else end
    end = src.find("*/", i)
    if end < 0:
        raise ValueError("unterminated block comment")
    return end + 2


def _skip_string(src, i):
    j = i + 1
    while j < len(src):
        if src[j] == "\\":
            j += 2
            continue
        if src[j] == '"':
            return j + 1
        j += 1
    raise ValueError("unterminated string literal")


def _ident_at(src, i):
    match = IDENT_RE.match(src, i)
    if not match:
        return None, i
    return match.group(0), match.end()


def _read_int(src, i):
    j = i
    while j < len(src) and src[j].isdigit():
        j += 1
    if j == i:
        raise ValueError(f"expected a number in reserved range at offset {i}")
    return int(src[i:j]), j


def _skip_trivia(src, i):
    while i < len(src):
        c = src[i]
        if c in " \t\n\r":
            i += 1
            continue
        if c == "/" and i + 1 < len(src) and src[i + 1] in "/*":
            i = _skip_comment(src, i)
            continue
        return i
    return i


def _parse_reserved_statement(src, pos, entry):
    """Parse the body of one reserved statement (after the keyword, through its semicolon) into entry."""
    i = pos
    n = len(src)
    while i < n:
        c = src[i]
        if c == ";":
            return i + 1
        if c in ", \t\n\r":
            i += 1
            continue
        if c == "/" and i + 1 < n and src[i + 1] in "/*":
            i = _skip_comment(src, i)
            continue
        if c == '"':
            end = _skip_string(src, i)
            entry["names"].add(src[i + 1 : end - 1])
            i = end
            continue
        if c.isdigit():
            value, j = _read_int(src, i)
            word, end = _ident_at(src, _skip_trivia(src, j))
            if word == "to":
                start, next_i = _read_int(src, _skip_trivia(src, end))
                entry["numbers"].update(range(value, start + 1))
                i = next_i
            else:
                entry["numbers"].add(value)
                i = j
            continue
        raise ValueError(f"unexpected {c!r} in reserved statement")
    raise ValueError("unterminated reserved statement")


def parse_proto_reservations(src):
    """Extract every reserved number and name from a proto source file.

    Returns a mapping of dot-separated message or enum scope (for example ``RegisterRequest.PoolRef``) to a
    dict with ``numbers`` and ``names`` sets. Ranges expand to individual values: ``reserved 2 to 5`` yields
    2, 3, 4, and 5. The scanner tracks braces to keep the current scope and skips comments and string
    literals; anything it cannot understand inside a reserved statement is an error, so new proto syntax
    fails loudly instead of being silently ignored.
    """
    reserved = {}
    stack = []
    scope_name = ""
    want_scope_name = False

    i = 0
    n = len(src)
    while i < n:
        c = src[i]
        if c == "/" and i + 1 < n and src[i + 1] in "/*":
            i = _skip_comment(src, i)
        elif c == '"':
            i = _skip_string(src, i)
        elif c == "{":
            stack.append(scope_name or None)
            scope_name = ""
            i += 1
        elif c == "}":
            if not stack:
                raise ValueError("unbalanced closing brace")
            stack.pop()
            i += 1
        else:
            word, j = _ident_at(src, i)
            if word is None:
                i += 1
            elif want_scope_name:
                scope_name = word
                want_scope_name = False
                i = j
            elif word in ("message", "enum"):
                want_scope_name = True
                i = j
            elif word == "reserved":
                path = ".".join(name for name in stack if name)
                if not path:
                    raise ValueError("reserved statement outside a message or enum")
                entry = reserved.setdefault(path, {"numbers": set(), "names": set()})
                i = _parse_reserved_statement(src, j, entry)
            else:
                i = j

    if stack:
        raise ValueError(f"unbalanced braces: {len(stack)} blocks left open")

    return reserved
