#!/usr/bin/env bash
# Publishes the project named by a release tag, <project-path>/v<version>, to the
# straw package registry on git.kwilabs.net.
# Usage: release.sh <tag>
set -euo pipefail

tag=$1
project=${tag%/v*}
version=${tag##*/v}
host=git.kwilabs.net
registry=https://$host/api/packages/straw
root=$(git rev-parse --show-toplevel)
cd "$root"

[[ "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)([-+][0-9A-Za-z.-]+)?$ ]] ||
  { echo "tag $tag does not end in /v<semver>" >&2; exit 1; }

require_version() {
  test "$1" = "$version" || { echo "$project declares version $1, tag says $version" >&2; exit 1; }
}

docker_login() {
  "$root/scripts/ci/install-docker.sh"
  echo "$PACKAGES_TOKEN" | docker login "$host" -u "$PACKAGES_USER" --password-stdin
}

publish_python() {
  require_version "$(sed -n 's/^version = "\(.*\)"$/\1/p' "$project/pyproject.toml" | head -1)"
  (cd "$project" && rm -rf dist && uv build --no-sources &&
    uv publish --publish-url "$registry/pypi" -u "$PACKAGES_USER" -p "$PACKAGES_TOKEN" dist/*)
}

publish_server() {
  (cd server && make test)
  dist=$(mktemp -d)
  for os in linux darwin; do
    for arch in amd64 arm64; do
      for command in control egress straw; do
        (cd server && CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -buildvcs=true -ldflags='-s -w' \
          -o "$dist/straw-${command}_${os}_${arch}" "./cmd/$command")
      done
    done
  done
  (cd server && go run github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@v1.9.0 mod -json -output "$dist/straw.cdx.json")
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
  bindings/go | sdks/go) scripts/publish-go.sh "$tag" "$project" "v$version" ;;
  bindings/python | sdks/python | tools/playwright_stealth) publish_python ;;
  bindings/swift) scripts/publish-swift.sh "$tag" "$project" straw-protos-swift "$version" ;;
  sdks/ios) scripts/publish-swift.sh "$tag" "$project" straw-sdk-ios "$version" ;;
  *) echo "no release recipe for $project" >&2; exit 1 ;;
esac
