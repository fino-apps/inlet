#!/usr/bin/env bash
set -euo pipefail

version=${1:-0.2.0-1}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+-[0-9]+$ ]] || exit 2
command -v zig >/dev/null || { printf 'Zig is required to build the DSM package.\n' >&2; exit 1; }
export COPYFILE_DISABLE=1 LC_ALL=C

cd "$(dirname "$0")/../.."
root=$PWD
source_dir=$root/deploy/synology
output=$root/.fino/release/inlet-$version-dsm7-x86_64.spk
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage"/{payload/bin,spk} "$(dirname "$output")"

cp -R "$source_dir/payload/." "$stage/payload/"
cp -R "$source_dir/conf" "$source_dir/scripts" "$stage/spk/"
# The SQLite driver needs CGO. Link musl statically for DSM compatibility.
(cd backend && GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=1 CC='zig cc -target x86_64-linux-musl' \
    go build -trimpath -tags='netgo osusergo' -ldflags='-s -w -linkmode=external -extldflags=-static' \
    -o "$stage/payload/bin/inlet-server" ./cmd/inlet-server)
(cd frontend && VITE_DSM_WINDOW=on npm run build -- --outDir "$stage/payload/web" &&
    node brand/icons.mjs "$stage/payload/ui")
mkdir -p "$stage/payload/configs"
cp backend/configs/*.yaml "$stage/payload/configs/"
printf 'logs:\n  level: info\n  encode: console\n' > "$stage/payload/configs/logs.yaml"
cp "$stage/payload/ui/icon_64.png" "$stage/spk/PACKAGE_ICON.PNG"
cp "$stage/payload/ui/icon_256.png" "$stage/spk/PACKAGE_ICON_256.PNG"
tar -C "$stage/payload" -czf "$stage/spk/package.tgz" .
checksum=$(openssl dgst -md5 -r "$stage/spk/package.tgz" | cut -d " " -f 1)
cat > "$stage/spk/INFO" <<INFO
package="inlet"
displayname="Inlet"
version="$version"
description="Inlet file transfer and synchronization"
maintainer="Inlet"
arch="x86_64"
os_min_ver="7.2-72806"
checksum="$checksum"
dsmuidir="ui"
dsmappname="SYNO.SDS.App.Inlet.Instance"
instuninst_restart_services="nginx.service"
startstop_restart_services="nginx.service"
INFO
tar -C "$stage/spk" -cf "$stage/inlet.spk" INFO package.tgz scripts conf PACKAGE_ICON.PNG PACKAGE_ICON_256.PNG
mv "$stage/inlet.spk" "$output"
printf '%s\n' "$output"
