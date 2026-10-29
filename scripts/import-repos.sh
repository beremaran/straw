#!/usr/bin/env bash
# Imports every repo in repos.tsv into its path, keeping full history of its
# default branch (or the branch in the third column) and its tags, renamed to
# <repo>/<tag>. Safe to rerun: a repo whose history is already merged is skipped.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
source_base=${SOURCE_BASE:-ssh://git@git.kwilabs.net:2222/straw}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

cd "$root"
git diff --quiet HEAD || { echo "working tree is dirty" >&2; exit 1; }

while IFS=$'\t' read -r repo path branch; do
  git clone --quiet --bare "$source_base/$repo.git" "$work/$repo" </dev/null
  branch=${branch:-$(git -C "$work/$repo" symbolic-ref --short HEAD)}
  (cd "$work/$repo" && uvx --quiet --from git-filter-repo==2.47.0 git-filter-repo --quiet \
    --to-subdirectory-filter "$path" --tag-rename ":$repo/")
  head=$(git -C "$work/$repo" rev-parse "$branch")

  if git merge-base --is-ancestor "$head" HEAD 2>/dev/null; then
    echo "skip $repo (already imported)"
    continue
  fi
  git fetch --quiet --no-tags "$work/$repo" "$branch" "+refs/tags/*:refs/tags/*"
  if [ -e "$path" ] && ! git merge-base HEAD "$head" >/dev/null; then
    echo "$path exists but does not hold $repo history" >&2
    exit 1
  fi

  git merge --quiet --allow-unrelated-histories --no-ff --no-edit \
    -m "Import $repo into $path" "$head"
  echo "imported $repo -> $path ($branch @ $head)"
done < <(tail -n +2 repos.tsv)
