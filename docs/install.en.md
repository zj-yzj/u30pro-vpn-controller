# Installation and recovery

[简体中文](install.md) · [Device preparation](setup.en.md) · [Project home](../README.en.md) · [Usage](usage.en.md) · [FAQ](faq.en.md)

**v2.2.0 supports fresh installations and upgrades from unmodified official v1.3.0 on rooted U30 Pro B23 devices.** Already on v1.3.0? Follow the [upgrade guide](upgrade.en.md) and leave your old module installed. Leave other releases, custom builds and manual deployments in place.

**Already on RC1 or RC2?** Keep your module and its matching plugin. Do not install v2.2.0 over either build. If you need to reimport the plugin on RC2, use the [RC2 plugin](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt).

Fresh installation, upgrade, connectivity and removal on hardware remain unverified. Earlier personal deployments are historical evidence only. See [Testing](testing.en.md).

If the device is not rooted or UFI is not installed, start with [Device preparation to working VPN](setup.en.md), which includes the B23 rooting record and UFI setup.

## Before installation

Check the following profile before opening either installer. **Magisk can replace a pending module with the same ID before the ZIP runs its checks.** Stop if a module update is staged. Only the supported v1.3.0 upgrade may have an existing installation.

| Item | Required profile |
| --- | --- |
| Device and model properties | U30 Pro; both `MU5358` |
| System | Stock Android, API `35`, `arm64-v8a` |
| Firmware display | `U30ProV1.0.0B23` |
| Root manager | Magisk 28.1+; version code at least `28100` |
| SELinux | Already `Permissive` |
| Hotspot network | `br0`, `192.168.0.1/24`, IPv4 forwarding enabled, SFP baseline `1` |
| Fresh installation | No existing project runtime, module, same-package control app or conflicting reserved network objects |
| Upgrade | Keep the [original v1.3.0](upgrade.en.md) module, controller and data installed. Turn VPN off and wait for pending operations to finish. |
| Web interface | Existing UFI-TOOLS with working login and authenticated root API |
| Core and storage | Upgrades reuse the verified existing core. For a fresh installation the U30 Pro must be able to read the [preloaded core](#mihomo-core) or reach official GitHub release assets. The installer also checks free space. |

The installer checks this profile and does not obtain root, flash firmware or lower SELinux enforcement. Other firmware, KernelSU, APatch, other hotspots and OpenWrt need separate integration. Keep your usual device-management and recovery access available.

The installer checks a minimum Magisk version. The [historical B23 bundle](root-b23.en.md) specifies its matching `28103`. Complete that environment’s repair and reboot checks before continuing.

<details>
<summary>Existing installations and Magisk staging</summary>

For a fresh installation, check that `/data/adb/u30pro-vpn`, `/data/adb/modules/codex_u30pro_vpn` and `/data/adb/modules_update/codex_u30pro_vpn` are absent. Also check for the control app package `com.codex.u30vpn`. Preserve existing installations and have their state reviewed rather than deleting them to pass checks.

For manual ZIP installation, Magisk can replace same-ID staged content before this project's checks run. An existing `codex_u30pro_vpn` stage is therefore not protected by those checks. Use one route at a time.

</details>

## Files to download

Use matching files from **Assets** on the [v2.2.0 release page](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0).

| File | Purpose |
| --- | --- |
| [`U30ProVPN-2.2.0-Magisk.zip`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Magisk.zip) | Install through Magisk on the U30 Pro |
| [`U30ProVPN-2.2.0-Installer.apk`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Installer.apk) | Android entry on the U30 Pro, containing the same ZIP |
| [`U30ProVPN.txt`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN.txt) | Import into UFI. When upgrading, disable the old plugin and use this version |
| [`SHA256SUMS`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/SHA256SUMS) | Checksums for the downloads |

Download one installer, the plugin and `SHA256SUMS`. Compare both downloads against the checksum list using `Get-FileHash -Algorithm SHA256 -LiteralPath "downloaded-file"` in PowerShell. [`APK-CERTIFICATE.txt`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/APK-CERTIFICATE.txt) and [`release-manifest.json`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/release-manifest.json) provide signer and build details. GitHub’s automatic **Source code** archives contain source files only.

<a id="the-core-is-downloaded-online"></a>

## Mihomo core

Neither installer bundles Mihomo. [Upgrades from v1.3.0](upgrade.en.md) verify and reuse the existing core. The following steps cover fresh installations.

Both installers check the U30 Pro’s shared storage first. **Offline preparation covers the core only.** Subscription downloads and node traffic still require connectivity.

| Option | Before installing the module |
| --- | --- |
| Offline or no GitHub access on the U30 Pro | Download the [official Mihomo gzip file](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz) and check its hash below. Keep the original name and compressed format. Copy it to `/sdcard/Download/mihomo-android-arm64-v8-v1.19.32.gz` on the **U30 Pro**. |
| Online | Ensure that the device can reach [Mihomo v1.19.32 on GitHub](https://github.com/MetaCubeX/mihomo/releases/tag/v1.19.32) and IPv4 DNS `223.5.5.5:53`. The download is about **21.9 MB**. |

A missing file or restricted read access triggers an online download attempt. **A readable local file that fails verification stops installation** (`offline_core_invalid`). Check the filename, size and SHA-256 and obtain the correct file from the upstream release before retrying.

<details>
<summary>Download verification and network details</summary>

The root helper checks the size and SHA-256 of both the compressed and decompressed bytes. Online downloads also require valid TLS.

| Content | Bytes | SHA-256 |
| --- | ---: | --- |
| gzip download | `21866463` | `42b1f2be8702484d3ae6238daab392622f54bd0d264966700f1f28f52596e326` |
| Executable | `64045272` | `bb9afbd48717f92d59e07da35fb694b83d40d6edb63eb9033c2ee4174137d195` |

The core must match the release pins regardless of the source. Keep enough space for the compressed file, expanded executable and installation staging.

</details>

## Route 1: Magisk ZIP

The two routes below describe fresh installations. For v1.3.0, use the [upgrade instructions](upgrade.en.md) to check your existing nodes without re-entering the subscription.

1. Transfer `U30ProVPN-2.2.0-Magisk.zip` to the **U30 Pro itself**.
2. In Magisk, open **Modules**, install from local storage and select the ZIP.
3. Wait for the core check to finish. When Magisk confirms staging, reboot.
4. After startup, use the module card's **Action** to open “VPN 控制”. Allow initialization to finish if it is not ready yet.
5. Confirm **VPN off, no nodes and no saved subscription**, then continue below.

## Route 2: Android installer APK

Install this APK on the **U30 Pro**, using your usual device-management method.

1. Install `U30ProVPN-2.2.0-Installer.apk` and open “U30 Pro VPN 安装”.
2. Tap **安装 / 升级** (Install / Upgrade) and approve its root request in Magisk.
3. Wait for confirmed staging, then tap **现在重启** (Reboot now), or reboot later yourself.
4. After reboot, reopen the installer and tap **打开控制** (Open control), or use the Magisk module's Action.
5. Confirm the controller starts with VPN off and an unconfigured subscription.

<details>
<summary>Installing with ADB and handling an interrupted result</summary>

With the U30 Pro selected as your ADB target, run from the download directory:

```sh
adb install "U30ProVPN-2.2.0-Installer.apk"
adb shell am start --user 0 -n com.codex.u30vpn.installer/.MainActivity
```

Select the correct target first if multiple devices are connected. The installer package is `com.codex.u30vpn.installer`; the everyday controller is `com.codex.u30vpn`. ADB transfers and opens the installer; module installation still needs Magisk and root consent on the U30 Pro.

The installer verifies the embedded ZIP and calls `magisk --install-module`. It has no `INTERNET` permission. The root helper reads the preloaded core or downloads it. If the result times out or is unknown, inspect Magisk before retrying. Installation may still be in progress.

</details>

## Enter your first subscription and enable VPN

1. Connect a trusted computer or phone to your U30 Pro and sign in to [UFI](http://192.168.0.1:2333/). Check its root functions.
2. Use **插件功能 → 添加插件(.txt文件) → 提交** (Plugins → Add .txt plugin → Submit) to import `U30ProVPN.txt`.
3. Open Subscription, enter your own HTTPS URL on port 443 or 8443 and tap “保存并更新” (Save and update).
4. Wait for the nodes to appear. VPN remains off and Rule mode is selected by default.
5. Pick a node and enable VPN. Wait for the running state, then check the exit, DNS and HTTPS from a client. You can select a different node for Global mode.

Add or change the URL through UFI. The round screen can update a saved URL. Tap “节点 → 测速” on the round screen or “手动测速” on the web for a full latency check. Swipe a single node left and tap “测速” to check just that node. Web Refresh only reads existing results.

While VPN runs, LAN access to stock WebUI ports 80, 443, 8080 and 8443 is restricted. UFI stays on port 2333. Basic VPN controls do not need a stock password saved in the plugin. For hotspot controls and personal Wi-Fi, first confirm trusted USB access to UFI, then follow [External Wi-Fi](usage.en.md#external-wi-fi).

## Round-screen shortcut

More → Shortcut adds an optional floating button to the unlocked stock Home screen. Allow display over other apps in system settings, then enable the shortcut. You can also keep using Magisk's Action or the installer's Open control button.

Exiting the app or disabling the shortcut leaves VPN running. Use **Disable VPN** to stop it and check that clients return to stock networking.

## Reboots, repeated installation and recovery

Normal boots use your saved desired VPN state. If it was enabled, the gateway starts after Android is ready; there is a cold-boot window before the tunnel and its protection are ready.

<details>
<summary>Installation state and recovery limits</summary>

The first boot of a fresh installation creates an empty node list, a device-generated management key and trust for the installed control APK, with VPN off. It does not import another device's subscription, UID, trust or private signing key.

An [upgrade from v1.3.0](upgrade.en.md) keeps the subscription, cached nodes, selection and management key, selects Global mode and leaves VPN off. If boot was interrupted, reboot once more to resume a verifiable transaction. Automatic rollback and APK downgrades are not guaranteed. Keep existing data intact and never copy trust files between devices.

Magisk's disable setting controls later module startup; it need not stop a gateway already running. Disable VPN and check stock connectivity before disabling or removing the module.

See [Testing](testing.en.md) for the scope of this release and the status of device checks.

</details>

## Uninstalling and retained data

1. If you have used external Wi-Fi, keep USB connected. Open “外接 Wi-Fi” in UFI. Saved networks appear in external mode. Tap “移除” (Remove) for each network you want forgotten and refresh to confirm. Uninstall does not erase saved Wi-Fi networks automatically.
2. If still in external or USB-only mode, tap “切回 5G + 恢复热点” (Return to cellular and restore the hotspot). Confirm that external mode is off and the hotspot is on. If you saved a stock admin password, tap “清除已保存信息” (Clear saved information). This clears the plugin’s authentication digest and leaves your stock password unchanged.
3. Disable VPN and check stock client connectivity. Remove the module in Magisk and reboot as prompted. Removing an APK alone leaves the module installed. Remove the UFI plugin separately if desired.

Upgraded devices also keep the [pre-upgrade runtime](upgrade.en.md). The installer retains a root-private backup that may include the subscription URL, credentials, keys, state and any remaining stock authentication digest. Keep it private. Cleanup removes only verified project objects and the matching control APK.

For **cleanup deferred**, preserve runtime files, the installation journal, private backups and recovery access. `wifi_sta_active` indicates external Wi-Fi objects are still present. Exit external mode first and check for conflicts with other software. Android package and networking services may also need time to start. If Magisk already removed the module directory, see manual recovery below.

## Installation troubleshooting

| Symptom | Next step |
| --- | --- |
| Device, firmware, Magisk or SELinux mismatch | Check the required profile; preserve the current settings |
| Existing runtime, module, app or network objects | Preserve them and review the existing deployment |
| Core preparation, TLS, checksum or space failure | Confirm the local gzip filename, size and hash. For online downloads, also check the device’s connection, DNS `223.5.5.5:53`, clock and free space. |
| Root denied | Check Magisk and approve this installation's request on the U30 Pro |
| Installer timed out or result is unknown | Inspect Magisk's module state before retrying |
| Controller or local service unavailable after reboot | Allow startup to finish, then check that the module is enabled |
| Subscription required or node list empty | Import the UFI plugin and save your own supported subscription |
| No web panel | Import `U30ProVPN.txt` and check UFI login and root access |
| Cleanup deferred or networking unexpected after removal | Keep recovery access and review actual VPN/module state before further changes |

Report your version, firmware, installation route and error category in [project issues](https://github.com/zj-yzj/u30pro-vpn-controller/issues). Remove private data from logs and screenshots before sharing.

## Manual recovery after Magisk removed a deferred module

<details>
<summary>Maintainer procedure for restoring this release's cleanup tools</summary>

Magisk may delete a module directory even when its uninstall hook reports an error. To finish deferred cleanup, an experienced maintainer can restore the same release's tools:

1. Preserve `/data/adb/u30pro-vpn`, its installation journal and private backups. Wait for Android, PackageManager and networking tools to be ready.
2. Obtain this exact Release's Magisk ZIP and verify its SHA-256. Both active and staged `codex_u30pro_vpn` directories must be absent; review existing directories instead of replacing them.
3. In a trusted root shell, create `/data/adb/modules/codex_u30pro_vpn`, immediately create its `disable` marker, then restore the verified ZIP's original files into it. Do not run `customize.sh` or `magisk --install-module`; no new core download is needed.
4. Set root:root ownership, `0700` directories and the file modes in `manifest.json`: `0600` data and `0700` listed scripts/tools. Reject symlinks and extra hooks. Keep `disable` present.
5. Run in the same root shell:

   ```sh
   /data/adb/modules/codex_u30pro_vpn/u30setup uninstall --module /data/adb/modules/codex_u30pro_vpn
   ```

6. Require `ok: true`, `complete: true` and a backup path. Check stock client connectivity, then finish module removal and reboot in Magisk. On deferred or ownership errors, preserve current data and investigate the error category. Do not flush global rules or delete private runtime directories.

This restores this release's cleanup entry point. It has not had clean-device acceptance and is not a recovery method for other versions, unknown deployments or an unbootable device.

</details>

## Developers and licenses

See [Building](building.en.md) for source builds and release signing, and [Device integration](device-integration.en.md) for the fixed baseline and trust setup. Original project code and documentation use [MIT](../LICENSE); upstream components retain their own licenses in [Third-party notices](../THIRD_PARTY_NOTICES.md). The separately downloaded Mihomo binary is obtained from its upstream release.
