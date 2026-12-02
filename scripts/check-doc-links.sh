#!/usr/bin/env bash
# Checks that every relative markdown link target in the repository resolves
# to an existing file, and that any fragment (#heading) resolves to a heading
# in that file. Skips http(s): and other scheme URLs, mailto: links, and
# pure in-page anchors; strips fragments, link titles, and the parens and
# angle brackets around markdown and autolink targets. Targets are resolved
# relative to the file that contains them. Each broken link is listed as
# `file:line: target` and the script exits non-zero when any are found.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

fence_re='^[[:space:]]{0,3}(```|~~~)'
inline_re='\[([^][]*)\]\(([^)]*)\)'
refdef_re='^[[:space:]]*\[([^][]+)\]:[[:space:]]*([^[:space:]]+)'

# Normalize a path by resolving . and .. components.
# Uses a simple algorithm: split by /, process segments, reconstruct.
normalize_path() {
  local path=$1
  # Resolve absolute paths first.
  if [[ $path != /* ]]; then
    path="./$path"
  fi
  local IFS='/'
  read -ra segments <<< "$path"
  local result=()
  for seg in "${segments[@]}"; do
    case $seg in
      ''|'.') ;;
      '..')
        if (( ${#result[@]} > 0 )); then
          unset 'result[${#result[@]}-1]'
        fi
        ;;
      *)
        result+=("$seg")
        ;;
    esac
  done
  local normalized="${result[0]}"
  for (( i=1; i<${#result[@]}; i++ )); do
    normalized+="/${result[$i]}"
  done
  # Prefix with ./ if not absolute.
  if [[ $path != /* ]]; then
    echo ".$normalized"
  else
    echo "$normalized"
  fi
}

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

# Generate a GitHub-style anchor name from a heading string.
heading_to_anchor() {
  local text=$1
  # Remove leading/trailing whitespace.
  text=${text#"${text%%[![:space:]]*}"}
  text=${text%"${text##*[![:space:]]}"}
  # Lowercase.
  text=$(printf '%s' "$text" | tr '[:upper:]' '[:lower:]')
  # Replace spaces and punctuation with hyphens, then collapse consecutive hyphens.
  text=$(printf '%s' "$text" | sed 's/[^a-z0-9_-]/-/g; s/-\{2,\}/-/g; s/^-//; s/-$//')
  printf '%s' "$text"
}

# Extract all anchor names from a file's headings into ANCHORS array.
# ANCHORS is a global array of "normalized_path:anchor" strings.
ANCHORS=()
extract_anchors() {
  local file=$1
  local norm
  norm=$(normalize_path "$file")
  while IFS= read -r line; do
    # Match markdown headings: lines starting with 1-6 #'s followed by a space.
    if [[ $line =~ ^#{1,6}[[:space:]]+(.*) ]]; then
      local text=${BASH_REMATCH[1]}
      local anchor
      anchor=$(heading_to_anchor "$text")
      if [[ -n $anchor ]]; then
        ANCHORS+=("${norm}:${anchor}")
      fi
    fi
  done < "$file"
}

# Check if a file contains a heading with the given fragment/anchor.
file_has_anchor() {
  local file=$1 anchor=$2
  local norm
  norm=$(normalize_path "$file")
  for a in "${ANCHORS[@]}"; do
    if [[ $a == "${norm}:${anchor}" ]]; then
      return 0
    fi
  done
  return 1
}

# Record one broken link target; prints `file:line: target`.
check_target() {
  local file=$1 lineno=$2 target=$3 t cand dir fragment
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
  # Extract fragment if present.
  fragment=""
  if [[ $t == *'#'* ]]; then
    fragment=${t##*'#'}
    t=${t%%'#'*}
  fi
  # Strip the fragment; an empty remainder was a pure anchor.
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
  # If there's a fragment, validate it exists as a heading in the target file.
  if [[ -n $fragment ]]; then
    if ! file_has_anchor "$cand" "$fragment"; then
      printf '%s:%s: %s (fragment "#%s" not found in %s)\n' "$file" "$lineno" "$target" "$fragment" "$cand"
      return 1
    fi
  fi
  return 0
}

broken=0
# First pass: extract all anchors from all markdown files.
while IFS= read -r file; do
  extract_anchors "$file"
done < <(
  find . -name '*.md' \
    -not -path './.git/*' \
    -not -path '*/.venv/*' \
    -not -path '*/node_modules/*' \
    -not -path '*/.ruff_cache/*' \
    -not -path '*/.egg-info/*' \
    -not -path '*/*.egg-info/*' | sort
)

# Second pass: check all links.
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