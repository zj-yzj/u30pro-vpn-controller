# Building and verification

[简体中文](building.md) · [Project home](../README.en.md)

Run commands from the repository root unless another directory is stated.
Install Node.js 18 or newer, npm, Go 1.27 or a compatible toolchain, and JDK 17.
Android builds also require Android Platform 35 and Build Tools 35.
SDKs and signing identities are supplied by the person building the project.

For installation, use the [v2.2.0-rc.2 prerelease](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0-rc.2)
and the [installation](install.en.md) or [v1.3.0 upgrade](upgrade.en.md) guide. A locally signed build cannot update an app signed with another key. Hardware acceptance for this build is pending.

## Build both release entries

`release/build.ps1` requires PowerShell 7 and builds Linux/arm64 `u30setup`, `webctl` and `webbridge`, signs
the circular control APK, renders fixed supervisor digests and packages a Magisk
ZIP. It then embeds those exact ZIP bytes in the separate installer APK.
The ZIP includes `config-rule.yaml`, `config-global.yaml` and three local MRS rule sets pinned in `release/rules.json`. Upgrades verify and reuse the existing Mihomo binary. Fresh installs verify Mihomo from a [preloaded file or online download](install.en.md#mihomo-core).

Start from a clean Git checkout. Install locked dependencies using `npm ci` or use the external runtime below. Set variables for your toolchain, a **fresh empty directory
outside the checkout** and a dedicated release keystore, password file and alias.

```powershell
./release/build.ps1 -Go $goExe -JavaHome $jdkHome -AndroidJar $androidJar `
  -BuildTools $buildTools -OutputDir $releaseOut -Keystore $releaseKeystore `
  -KeystorePasswordFile $passwordFile -KeyAlias $keyAlias
./release/verify.ps1 -Assets $releaseOut
```

`-Node` can select Node explicitly. Use `U30PRO_NODE_RUNTIME` for pinned Forge
dependencies installed outside the checkout. Supply the Android toolchain and
release signer explicitly. Keep a dedicated
release identity separate from the development device, reuse it for subsequent
releases and back it up privately. Store keys and password files outside the checkout.

For the RC2 label correction only, `-ReuseRC2ControlAPK` takes the original signed RC2 control APK extracted from the official module. The build compares its pinned SHA-256 and signer and verifies that its manifest, DEX and resources match a fresh build. Omit this option for a normal build. The plugin badge and preview derive their version from `package.json`. The release build checks that version against both Android apps, all three Go binaries and the module.

Upload only `U30ProVPN-2.2.0-rc.2-Magisk.zip`,
`U30ProVPN-2.2.0-rc.2-Installer.apk`, `U30ProVPN.txt`, `APK-CERTIFICATE.txt`,
`release-manifest.json` and `SHA256SUMS`. The output `work/` directory contains
intermediate files and is not an asset. For the standalone installer build with
`-ModuleZip`, parameters and host tests, see [installer documentation](../installer-app/README.md).

Verification checks the clean source record, configuration and rule hashes, file inventory and embedded ZIP. For a custom signer, supply `-ExpectedCertificateSHA256` from a trusted copy of the certificate. Independently verify both APK signatures with Android Build Tools’ `apksigner verify --print-certs`.
Record results and skipped checks in the release notes. See [Testing](testing.en.md)
for host-test coverage and device-validation records.

## Web plugin and offline preview

```sh
npm ci
npm test
npm run test:release
npm run build
npm run test:preview
npm run preview
```

Open the loopback URL printed by the preview server. The preview runs with
synthetic nodes and in-memory state; it does not connect to the hotspot or
read its subscription. The generated plugin, HTML, JavaScript and manifest
are placed in `build/web-ui/` by default, outside the source directories.
This build directory is ignored by Git.

The lockfile pins node-forge. The builder additionally verifies the upstream
distribution file's SHA-256 and embeds the selected complete BSD notice.
The generated plugin loads no CDN scripts.

See [web UI documentation](../web-manager/ui/README.md) for custom output
directories, the `U30PRO_UI_OUT` setting, and externally installed test dependencies.

## Go backend

Put `java` and `javac` on PATH so the Java/Go envelope interoperability test
runs. The test is skipped when the JDK is unavailable; include any skips in
your test report.

```sh
cd web-manager
go test -count=1 ./...
go test -count=1 -tags diagnostic ./...
go vet ./...
go vet -tags diagnostic ./...
```

For Android arm64 targets, build Linux/arm64 executables with CGO disabled.
Example in PowerShell, from `web-manager/`:

```powershell
$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOARCH = 'arm64'
go build -trimpath -ldflags='-s -w' -o build/webctl ./cmd/webctl
go build -trimpath -ldflags='-s -w' -o build/webbridge ./cmd/nativebridge
```

Clear cross-compilation environment variables before returning to host tests.
The normal build does not enable the optional `diagnostic` build tag.
Build output is ignored by Git. Release modules contain the compiled project programs.

## Android application

Use `native-manager/build.ps1` with `JAVA_HOME` and `ANDROID_SDK_ROOT`, or
explicit toolchain paths. The build does not need Gradle. From the repository root:

```powershell
./native-manager/build.ps1 -JavaHome $jdkHome -AndroidJar $androidJar -BuildTools $buildTools
node ./native-manager/android/tests/round-screen-geometry.mjs
```

The default output is an **unsigned APK** under `native-manager/build/`.
The script compiles Android sources and executes host crypto and swipe tests.
For `TestOnly`, custom output directories, explicit signing options and the
smoke test, see [native application documentation](../native-manager/README.md).

Keep signing keys and password files outside the repository. Installation also
requires a signing identity and root-side trust provisioning; see the native
application documentation for those steps.

## Publication checks

```sh
node scripts/check-publication.mjs
node scripts/check-doc-links.mjs
```

Run publication checks on a clean source tree without build outputs or dependency
caches. The publication scanner reports locations and categories rather than
matching secret values. It checks common sensitive file types, personal paths,
private-key material, non-example credential URLs and supported image assets.
The link checker validates local Markdown file and image references.
Review the changes alongside the check results before publishing.
