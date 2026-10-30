#!/usr/bin/env bash
# The runner mounts the host Docker socket into job containers but ships no
# Docker CLI. Installs a pinned CLI and buildx, registers arm64 emulation, and
# creates a builder that can build both architectures and push.
set -euo pipefail

docker_version=28.5.1
buildx_version=v0.29.1
binfmt_image=tonistiigi/binfmt:qemu-v9.2.2@sha256:1b804311fe87047a4c96d38b4b3ef6f62fca8cd125265917a9e3dc3c996c39e6
ci=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

"$ci/fetch-verified.sh" "https://download.docker.com/linux/static/stable/x86_64/docker-$docker_version.tgz" "docker-$docker_version.tgz" "$work"
tar -xzf "$work/docker-$docker_version.tgz" -C /usr/local/bin --strip-components=1 docker/docker
buildx_name=buildx-$buildx_version.linux-amd64
"$ci/fetch-verified.sh" "https://github.com/docker/buildx/releases/download/$buildx_version/$buildx_name" "$buildx_name" "$work"
mkdir -p ~/.docker/cli-plugins
install -m 0755 "$work/$buildx_name" ~/.docker/cli-plugins/docker-buildx

docker run --rm --privileged "$binfmt_image" --install arm64 >/dev/null
docker buildx inspect multiarch >/dev/null 2>&1 || docker buildx create --name multiarch --driver docker-container >/dev/null
docker buildx use multiarch
docker version --format 'docker {{.Client.Version}} -> engine {{.Server.Version}}'
