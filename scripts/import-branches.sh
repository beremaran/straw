#!/usr/bin/env bash
# Brings each branch in branches.tsv over as <repo>/<branch>, moved under the
# repo's path from repos.tsv, and checks its tree and commit count against the
# source. Safe to rerun.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
source_base=${SOURCE_BASE:-ssh://git@git.kwilabs.net:2222/straw}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$root"
fail=0

while IFS=$'\t' read -r repo branch; do
  path=$(awk -F'\t' -v r="$repo" '$1 == r { print $2 }' repos.tsv)
  src=$work/$repo
  [ -d "$src" ] || git clone --quiet --bare "$source_base/$repo.git" "$src" </dev/null
  want_tree=$(git -C "$src" rev-parse "refs/heads/$branch^{tree}")
  want_commits=$(git -C "$src" rev-list --count "refs/heads/$branch")

  rewritten=$work/$repo.rewritten
  if [ ! -d "$rewritten" ]; then
    git clone --quiet --bare "$src" "$rewritten"
    (cd "$rewritten" && uvx --quiet --from git-filter-repo==2.47.0 git-filter-repo --quiet \
      --to-subdirectory-filter "$path" --tag-rename ":$repo/")
  fi
  git fetch --quiet --no-tags "$rewritten" "+refs/heads/$branch:refs/heads/$repo/$branch"

  got_tree=$(git rev-parse "$repo/$branch:$path")
  got_commits=$(git rev-list --count "$repo/$branch")
  if [ "$want_tree" = "$got_tree" ] && [ "$want_commits" = "$got_commits" ] && git merge-base HEAD "$repo/$branch" >/dev/null; then
    echo "ok   $repo/$branch tree=$got_tree commits=$got_commits"
  else
    echo "FAIL $repo/$branch: tree $want_tree/$got_tree commits $want_commits/$got_commits"
    fail=1
  fi
done < <(tail -n +2 branches.tsv)

exit "$fail"
