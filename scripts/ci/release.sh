#!/usr/bin/env bash
# Checks and publishes the project named by a release tag,
# <project-path>/v<version>, to the straw package registry on git.kwilabs.net.
# A tag must sit on main, and the project's own checks must pass on it,
# including a build against the in-repo versions it pins.
# Usage: release.sh <tag>
set -euo pipefail

tag=$1
project=${tag%/v*}
version=${tag##*/v}
host=git.kwilabs.net
registry=https://$host/api/packages/straw
module_base=$host/straw/straw-monorepo
root=$(git rev-parse --show-toplevel)
cd "$root"

[[ "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)([-+][0-9A-Za-z.-]+)?$ ]] ||
  { echo "tag $tag does not end in /v<semver>" >&2; exit 1; }

git fetch --quiet origin main
git merge-base --is-ancestor HEAD origin/main || { echo "tag $tag is not on main" >&2; exit 1; }

require_version() {
  test "$1" = "$version" || { echo "$project declares version $1, tag says $version" >&2; exit 1; }
}

docker_login() {
  "$root/scripts/ci/install-docker.sh"
  echo "$PACKAGES_TOKEN" | docker login "$host" -u "$PACKAGES_USER" --password-stdin
}

# Go modules are fetched from the tag itself. git.kwilabs.net has no public DNS
# record, so the public proxy and checksum database cannot reach it. Fetching
# the version directly proves the tag resolves as a module.
publish_go() {
  make -C "$project" check
  scripts/check-published-deps.sh "$project"
  (cd "$(mktemp -d)" && GOPRIVATE=$host GOWORK=off go list -m "$module_base/$project@v$version")
}

publish_python() {
  local import_name=$1 dist
  require_version "$(sed -n 's/^version = "\(.*\)"$/\1/p' "$project/pyproject.toml" | head -1)"
  dist=$(mktemp -d)
  uv build --no-sources --directory "$project" --out-dir "$dist"
  uv run --isolated --no-project --index "$registry/pypi/simple" --with "$(ls "$dist"/*.whl)" \
    python -c "import $import_name"
  uv publish --publish-url "$registry/pypi" -u "$PACKAGES_USER" -p "$PACKAGES_TOKEN" "$dist"/*
}

publish_server() {
  scripts/check-published-deps.sh server
  dist=$(mktemp -d)
  for os in linux darwin; do
    for arch in amd64 arm64; do
      for command in control egress straw; do
        (cd server && GOWORK=off CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -buildvcs=true -ldflags='-s -w' \
          -o "$dist/straw-${command}_${os}_${arch}" "./cmd/$command")
      done
    done
  done
  (cd server && GOWORK=off go run github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@v1.9.0 mod -json -output "$dist/straw.cdx.json")
  cp server/THIRD_PARTY_NOTICES.md "$dist/"
  (cd "$dist" && sha256sum -- * > /tmp/SHA256SUMS && mv /tmp/SHA256SUMS SHA256SUMS)
  for file in "$dist"/*; do
    status=$(curl -s -o /dev/null -w '%{http_code}' -u "$PACKAGES_USER:$PACKAGES_TOKEN" --upload-file "$file" \
      "$registry/generic/straw/$version/$(basename "$file")")
    case "$status" in
      201) ;;
      409) echo "$(basename "$file") $version is already published" ;;
      *) echo "upload of $(basename "$file") failed ($status)" >&2; exit 1 ;;
    esac
  done

  docker_login
  for component in control egress; do
    docker buildx build --push --platform linux/amd64,linux/arm64 \
      -f "server/deploy/docker/Dockerfile.$component" \
      -t "$host/straw/straw-$component:$version" server
  done
}

publish_harvester() {
  require_version "$(node -p "require('./tools/harvester/package.json').version")"
  (cd tools/harvester && npm ci && npm run check && npm test)
  IFS=. read -r major minor _ <<<"${version%%[-+]*}"
  docker_login
  docker buildx build --push --platform linux/amd64,linux/arm64 \
    --build-arg "APP_VERSION=$version" \
    -t "$host/straw/harvester:$version" -t "$host/straw/harvester:$major.$minor" \
    -t "$host/straw/harvester:$major" -t "$host/straw/harvester:latest" tools/harvester
}

case "$project" in
  server) publish_server ;;
  tools/harvester) publish_harvester ;;
  bindings/go | sdks/go) publish_go ;;
  bindings/python) make -C "$project" check; publish_python straw_protos ;;
  sdks/python) make -C "$project" check; scripts/check-published-deps.sh "$project"; publish_python straw ;;
  tools/playwright_stealth) publish_python playwright_stealth ;;
  *) echo "no release recipe for $project" >&2; exit 1 ;;
esac
