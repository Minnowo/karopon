# Karopon for Android

The Android app runs the Karopon Go server in-process (or connects to a remote Karopon) and shows the web UI in a WebView. The Go server is cross-compiled with the NDK into a JNI library per ABI (`arm64-v8a`, `x86_64`) from [`golib`](golib), and it embeds the built web UI from `src/ui/dist`.

Everything needed to build (JDK, Gradle, Android SDK and NDK, Go) lives in a Docker image, so the only host requirement for building is Docker. Running the app also needs `adb` and a device or emulator.

## Building

All commands run from the repo root.
Docker is the only real dependecy outside of Make.

**1. Build the builder image**:

```sh
docker build -t karopon-android-build -f docker/Dockerfile.android.build docker
```

**2. Build the web UI.** (this will need to happen everytime the UI changes for it to reflect in the android app):

```sh
make install-js   # first time only
make generate
```

**3. Mount the build container** (leave this open for the Gradle daemon):

```sh
make docker-mount-android
```

**4. Build, inside the container:**

```sh
android/scripts/build.sh                  # assembleDebug
android/scripts/build.sh assembleRelease  # any gradle tasks
android/scripts/lint.sh                   # Android lint
```

The container runs as root (TODO: fix this), so files it creates (`android/app/build`, `android/logs`, the wrapper) are owned by root on the host.

### Release signing

Release builds are signed with the release keystore when these environment variables are set in the container (`docker run -e ...`), and with the debug key otherwise:

| Variable | |
|---|---|
| `RELEASE_STORE_FILE` | Path to the keystore, as seen inside the container |
| `RELEASE_STORE_PASSWORD` | Keystore password |
| `RELEASE_KEY_ALIAS` | Key alias |
| `RELEASE_KEY_PASSWORD` | Key password |

GitHub releases are built by the `Android Release` workflow (`.github/workflows/android-release.yml`): run it from the Actions tab with a tag. The header of that file lists the repository secrets it needs. Before a release, set `versionName` in `app/build.gradle.kts` to the tag (without a leading `v`) and raise `versionCode`; the workflow stops if either is off.

### Gradle wrapper

The Gradle wrapper isn't committed. Generate it with the below command, using same version as `GRADLE_VERSION` in `docker/Dockerfile.android.build`:
```sh
cd android && gradle wrapper --gradle-version 8.9
```
