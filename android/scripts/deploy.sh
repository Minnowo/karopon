#!/usr/bin/env bash
set -euo pipefail

# Builds the debug APK inside the running android build container
# (`make docker-mount-android`), then installs and launches it on the device
# adb is connected to. Runs on the host, not in the container.
#
# Usage: android/scripts/deploy.sh [-u] [-n]
#   -u  rebuild the web UI (src/ui/dist) first, since the app embeds it
#   -n  skip the build, just install and launch the existing APK

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ANDROID_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
REPO_DIR="$(cd "$ANDROID_DIR/.." && pwd)"

IMAGE="karopon-android-build"
PACKAGE="cc.headpats.karopon"
ACTIVITY="$PACKAGE/.MainActivity"

build_ui=0
build_apk=1

while getopts "un" opt; do
    case "$opt" in
    u) build_ui=1 ;;
    n) build_apk=0 ;;
    *)
        echo "usage: $0 [-u] [-n]" >&2
        exit 2
        ;;
    esac
done

if [[ $build_ui -eq 1 ]]; then
    echo "==> Building web UI"
    make -C "$REPO_DIR/src/ui" generate
fi

if [[ $build_apk -eq 1 ]]; then
    mapfile -t containers < <(docker ps --filter "ancestor=$IMAGE" --format '{{.ID}}')

    if [[ ${#containers[@]} -eq 0 ]]; then
        echo "No running $IMAGE container; start one with 'make docker-mount-android'." >&2
        exit 1
    fi

    if [[ ${#containers[@]} -gt 1 ]]; then
        echo "More than one $IMAGE container is running: ${containers[*]}" >&2
        exit 1
    fi

    # Same user and GRADLE_USER_HOME as the interactive shell, so this reuses
    # its gradle daemon if one is running.
    echo "==> Building APK in container ${containers[0]}"
    docker exec -w /workspace/android "${containers[0]}" bash scripts/build.sh assembleDebug
fi

abi="$(adb shell getprop ro.product.cpu.abi | tr -d '\r')"
apk="$ANDROID_DIR/app/build/outputs/apk/debug/app-$abi-debug.apk"

if [[ ! -f "$apk" ]]; then
    echo "No APK for device ABI '$abi' at $apk" >&2
    exit 1
fi

echo "==> Installing $(basename "$apk")"
adb install -r "$apk"

echo "==> Launching $ACTIVITY"
adb shell am start -n "$ACTIVITY"
