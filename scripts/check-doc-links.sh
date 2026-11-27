#!/usr/bin/env bash
# Checks that every relative markdown link target in the repository resolves
# to an existing file. Skips http(s): and other scheme URLs, mailto: links,
# and pure in-page anchors; strips fragments, link titles, and the parens and
# angle brackets around markdown and autolink targets. Targets are resolved
# relative to the file that contains them. Each broken link is listed as
# `file:line: target` and the script exits non-zero when any are found.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

fence_re='^[[:space:]]{0,3}(```|~~~)'
inline_re='\[([^][]*)\]\(([^)]*)\)'
refdef_re='^[[:space:]]*\[([^][]+)\]:[[:space:]]*([^[:space:]]+)'

# Remove inline code spans so markdown shown as an example is not followed.
strip_code() {
  local s=$1 out=
  while [[ $s == *'`'*'`'* ]]; do
    out+=${s%%'`'*}
    s=${s#*'`'}
    s=${s#*'`'}
  done
  STRIPPED=${out}${s}
}

# Record one broken link target; prints `file:line: target`.
check_target() {
  local file=$1 lineno=$2 target=$3 t cand dir
  t=$target
  t=${t//'%20'/ }
  # Trim surrounding whitespace.
  t=${t#"${t%%[![:space:]]*}"}
  t=${t%"${t##*[![:space:]]}"}
  # Drop an optional link title: (path "title").
  if [[ $t == *'"'* ]]; then
    t=${t%%'"'*}
    t=${t%"${t##*[![:space:]]}"}
  fi
  # Strip the angle brackets of ](<target>) and <target> autolinks.
  if [[ ${#t} -ge 2 && $t == '<'*'>' ]]; then
    t=${t:1:${#t}-2}
  fi
  # Ignore external links and pure in-page anchors.
  [[ -z $t || $t == 'mailto:'* || $t == '//'* || $t == *'://'* || $t == '#'* ]] && return 0
  # Strip the fragment; an empty remainder was a pure anchor.
  t=${t%%'#'*}
  [[ -z $t ]] && return 0
  if [[ $file == */* ]]; then
    dir=${file%/*}
    cand=$dir/$t
  else
    cand=$t
  fi
  if [[ ! -e $cand ]]; then
    printf '%s:%s: %s\n' "$file" "$lineno" "$target"
    return 1
  fi
  return 0
}

broken=0
while IFS= read -r file; do
  lineno=0
  in_fence=0
  fence=
  while IFS= read -r line || [[ -n $line ]]; do
    lineno=$((lineno + 1))
    if [[ $line =~ $fence_re ]]; then
      mark=${BASH_REMATCH[1]}
      if (( in_fence )); then
        [[ $mark == "$fence"* ]] && in_fence=0
        continue
      fi
      in_fence=1
      fence=$mark
      continue
    fi
    (( in_fence )) && continue
    strip_code "$line"
    rest=$STRIPPED
    while [[ $rest =~ $inline_re ]]; do
      match=${BASH_REMATCH[0]}
      check_target "$file" "$lineno" "${BASH_REMATCH[2]}" || broken=1
      pre=${rest%%"$match"*}
      rest=${rest:$((${#pre} + ${#match}))}
    done
    if [[ $STRIPPED =~ $refdef_re ]]; then
      check_target "$file" "$lineno" "${BASH_REMATCH[2]}" || broken=1
    fi
  done < "$file"
done < <(
  find . -name '*.md' \
    -not -path './.git/*' \
    -not -path '*/.venv/*' \
    -not -path '*/node_modules/*' \
    -not -path '*/.ruff_cache/*' \
    -not -path '*/.egg-info/*' \
    -not -path '*/*.egg-info/*' | sort
)

if (( broken > 0 )); then
  echo "check-doc-links: $broken broken link target(s) found" >&2
  exit 1
fi
