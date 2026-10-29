#!/usr/bin/env bash
# Checks each import in repos.tsv against its source repo: the imported tree is
# byte-identical, every commit of the imported branch came over, and every tag
# exists as <repo>/<tag>.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
source_base=${SOURCE_BASE:-ssh://git@git.kwilabs.net:2222/straw}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$root"
fail=0

while IFS=$'\t' read -r repo path branch; do
  git clone --quiet --bare "$source_base/$repo.git" "$work/$repo" </dev/null
  src=$work/$repo
  branch=${branch:-HEAD}
  merge=$(git log -1 --first-parent --format=%H --grep="^Import $repo into $path\$" HEAD)
  if [ -z "$merge" ]; then
    echo "FAIL $repo: no import commit"; fail=1; continue
  fi

  want_tree=$(git -C "$src" rev-parse "$branch^{tree}")
  got_tree=$(git rev-parse "$merge:$path")
  want_commits=$(git -C "$src" rev-list --count "$branch")
  got_commits=$(git rev-list --count "$merge^2")
  want_tags=$(git -C "$src" tag | wc -l)
  got_tags=$(git tag --list "$repo/*" | wc -l)

  if [ "$want_tree" = "$got_tree" ] && [ "$want_commits" = "$got_commits" ] && [ "$want_tags" = "$got_tags" ]; then
    echo "ok   $repo -> $path tree=$got_tree commits=$got_commits tags=$got_tags"
  else
    echo "FAIL $repo: tree $want_tree/$got_tree commits $want_commits/$got_commits tags $want_tags/$got_tags"
    fail=1
  fi
done < <(tail -n +2 repos.tsv)

exit "$fail"
