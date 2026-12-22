# Testing

[中文](testing.md) · [Project home](../README.en.md) · [Building](building.en.md)

## v2.2.0-rc.2 release candidate

**Host checks and simulated installation only.** A clean B23 hardware install, upgrade from v1.3.0, reboot, real client traffic, power loss and uninstall still need validation. Previous personal-use results apply to older versions.

| Check | Result |
| --- | --- |
| Go, standard and diagnostic suites on Windows | Passed with one POSIX-only skip in each suite, `TestBootstrapRejectsUnsafeProductionFileModes`. This permissions test and migration checks also passed under Linux (WSL). |
| Go vet and Linux/arm64 cross-builds | Passed |
| Installer | 63 core checks plus process deadlines and output limits passed |
| Round-screen app | Envelope interoperability, swipe gestures and 240 × 240 geometric bounds passed |
| Web plugin | 15 logic tests and local HTTP preview passed. Mock browser flows covered setting and clearing credentials, joining Wi-Fi, restoring the hotspot, subscription updates and mode switching |
| Packaging | 14 module, packaging and version tests passed, including the web badge and bridge version. Both APKs have the same signer. The embedded module is identical to the standalone ZIP |
| Rule data and configuration | Reproduced all three MRS files from the included lists. Parsed both configurations with Mihomo v1.19.32 for Windows using temporary paths and either an empty provider or a documentation-only node |
| Simulated installation | Checked 25 manifest records, staged 9 runtime files and rejected a modified rule. Used the official pinned Android archive to exercise preparation, two simulated boots, empty initial settings and uninstall. No packaged program ran |
| Upgrade from v1.3.0 | Exercise migration using the two release ZIPs, the pinned official core and synthetic user data. Simulated interruptions at eight steps, including both directory renames. Host tests cannot verify actual APK replacement or Magisk boot ordering on Android. |
| v1.3.0 data compatibility | Generated state with the original c4ec9c8 code on Linux, using a mock core and synthetic subscriptions. Empty, automatic and manually selected profiles migrated. An enabled VPN was rejected. |

### Reproduce the packaged test

Follow the [build instructions](building.en.md). Set `$v130Zip` to the downloaded [official v1.3.0 Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v1.3.0/U30ProVPN-1.3.0-Magisk.zip), `$officialCoreGzip` to the [original Mihomo archive](install.en.md#mihomo-core) and `$releaseOut` to the new build output directory. Run from the repository root and confirm that both tests ran. A skipped check does not count as a pass.

~~~powershell
$env:U30PRO_TEST_MODULE_ZIP = (Resolve-Path "$releaseOut/U30ProVPN-2.2.0-rc.2-Magisk.zip").Path
$env:U30PRO_TEST_OFFLINE_CORE = (Resolve-Path $officialCoreGzip).Path
$env:U30PRO_TEST_V130_ZIP = (Resolve-Path $v130Zip).Path
go -C web-manager test ./internal/installer -run '^Test(ReleaseModuleZIP|ReleaseUpgradeV130)$' -count=1 -v
~~~

### Hardware checklist

**Upgrade.** Start from a working official v1.3.0 installation with a test subscription and selected node. Follow the [upgrade guide](upgrade.en.md) once per installation route, each time starting with a separate v1.3.0 setup. Replace the plugin, verify the subscription, nodes, selection and Global mode, and confirm VPN remains off. Enable VPN and check client connectivity and settings after reboot. Check the private backup on the device only. Do not share its contents.

**Fresh installation.** Use a [supported device](install.en.md) with no prior deployment. Confirm VPN is off and the list empty on first boot. Import a test subscription, verify Wi-Fi and USB clients, the actual exit in both modes, manual single and group checks, then reboot and check the saved choices. Leave external Wi-Fi mode, restore the hotspot, switch off VPN and check stock connectivity after uninstall. Report only the version, symptoms and redacted error codes.

## v1.3.0 stable release checks

The stable release keeps the functionality tested on my own device, aligns release identifiers and advances Android version codes. These checks were rerun before publication:

| Check | Result |
| --- | --- |
| Go normal / diagnostic tests | 233 / 234 passing test events |
| Go vet | Passed |
| Web logic | 12 checks passed |
| Module, packaging and version consistency | 12 tests passed |
| Installer core and subprocess tests | 37 checks plus output-limit and timeout tests passed |
| Circular geometry | Passed |

The same POSIX file-permission test remains skipped on Windows. See `release-manifest.json`, `SHA256SUMS` and `APK-CERTIFICATE.txt` in the [v1.3.0 Release](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) for the build commit, asset digests and signing identity.

## v1.3.0-alpha.1 release checks

These results were recorded when the installer packages were built. The Release's `release-manifest.json` records their source commit and file digests. Later documentation changes do not change that build provenance.

| Check | Result |
| --- | --- |
| Go normal tests | 233 passing test events |
| Go diagnostic tests | 234 passing test events |
| Go vet and static Linux/arm64 builds | Passed |
| Web logic | 12 checks passed |
| Module and packaging | 10 tests passed |
| Installer | 37 core checks plus subprocess output-limit and timeout tests passed |
| Round-screen controller | Crypto interoperability, gestures and circular geometry passed |
| Release assets | APK signatures, ZIP inventory/modes and embedded ZIP identity passed |

Both Go runs skipped one POSIX file-permission test on Windows: `TestBootstrapRejectsUnsafeProductionFileModes`. Installer simulations also cover interrupted transactions, unknown applications, integrity failures, concurrent requests and deferred cleanup.

All six uploaded assets were downloaded from GitHub again and checked against their digests. Verification covered the module's 20 payload files, executable architecture, configuration pins and required licenses.

Commands are in [Building](building.en.md). Use `SHA256SUMS` from the same Release when checking downloads.
