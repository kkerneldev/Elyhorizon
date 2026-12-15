#!/usr/bin/env bash
set -euo pipefail

# package.sh LAUNCHER CLIENT VERSION OUTDIR
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
app=io.github.kkerneldev.Elyhorizon
version=$3
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9]+([.-][A-Za-z0-9]+)*)?$ ]]
out=$(mkdir -p "$4" && cd "$4" && pwd)
# Flatpak has a private /tmp; stage under HOME so the builder can access it.
work=$(mktemp -d "$HOME/elyhorizon-flatpak.XXXXXX")
trap 'rm -rf "$work"' EXIT

mkdir "$work/payload"
install -m755 "$1" "$work/payload/horizon-launcher"
install -m755 "$2" "$work/payload/horizon-client"
cp "$root/LICENSE" "$root/THIRD_PARTY_NOTICES.md" "$root/docs/elyby-account.md" \
  "$root/packaging/icons/hicolor/512x512/apps/horizon.png" \
  "$here/$app.desktop" "$here/$app.metainfo.xml" "$work/payload/"
cp "$here/$app.yml" "$work/"

cd "$work"
# Keep the user installation visible to the builder's private /tmp namespace.
export FLATPAK_USER_DIR=${FLATPAK_USER_DIR:-$HOME/.local/share/flatpak}
flatpak remote-add --user --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
# Ubuntu 22.04's builder invokes appstream-compose, removed from SDK 25.08.
# Use the maintained builder, which supports the SDK's appstreamcli instead.
flatpak install --user --noninteractive flathub org.flatpak.Builder
# Install dependencies on the host; the builder sandbox cannot autolaunch D-Bus.
flatpak install --user --noninteractive flathub \
  org.freedesktop.Sdk/x86_64/25.08 org.freedesktop.Platform/x86_64/25.08
# Flatpak rewrites XDG_DATA_HOME inside the sandbox. Point the nested builder at
# the host's user installation explicitly, including isolated CI installations.
flatpak_user_dir=${FLATPAK_USER_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/flatpak}
# Builder queries SDK metadata and runs build commands through the host's
# org.freedesktop.Flatpak service. Headless CI needs a session bus for that.
dbus-run-session -- flatpak run --filesystem="$work" --filesystem="$flatpak_user_dir" \
  --env=FLATPAK_USER_DIR="$flatpak_user_dir" --cwd="$work" org.flatpak.Builder \
  --user --verbose --disable-rofiles-fuse \
  --arch=x86_64 --default-branch=stable --repo=repo build "$app.yml"
flatpak build-bundle --arch=x86_64 --runtime-repo=https://dl.flathub.org/repo/flathub.flatpakrepo \
  repo "$out/Elyhorizon-$version-linux-x86_64.flatpak" "$app" stable
