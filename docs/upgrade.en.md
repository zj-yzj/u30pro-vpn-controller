# Upgrade from v1.3.0 and keep your subscription

[简体中文](upgrade.md) · [Home](../README.en.md) · [Download v2.2.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0) · [Fresh install](install.en.md)

**Leave the old module and subscription in place.** This path requires a working, unmodified [official v1.3.0 installation](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) on a [supported U30 Pro B23](install.en.md#before-installation). Leave other releases, custom builds, manual deployments and incomplete installations in place.

**Already on RC1 or RC2?** Keep your module and its matching plugin. Do not install v2.2.0 over either build. If you need to reimport the plugin on RC2, use the [RC2 plugin](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt).

This release has only had [host simulations](testing.en.md). If the hotspot is your only connection, consider waiting for hardware validation. Clients may connect directly while VPN is off. Pause any work that requires VPN, keep power and management access available, and keep a private copy of the original subscription URL.

## Prepare

1. Choose **one** [installer APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Installer.apk) or [Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Magisk.zip). Also download the matching [UFI plugin](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN.txt) and [SHA256SUMS](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/SHA256SUMS). [Verify the downloads](install.en.md#files-to-download). The upgrade verifies and reuses the existing Mihomo core.
2. **Switch VPN off before installing either the APK or the ZIP.** Tap “关闭 VPN” (Disable VPN) in v1.3.0. Wait until VPN is off and any subscription updates, node changes and latency checks have finished. Exiting the app leaves VPN running. In Magisk, check that the module is enabled with no pending reboot, update or removal.
3. Close the old plugin page. Leave the old controls alone until after the reboot. Keep the old module, controller and app data installed.

## Install and verify

1. On the **U30 Pro itself**, use just one route. For the APK, install or update “U30 Pro VPN 安装”, open it, tap “安装 / 升级” (Install / Upgrade) and approve the Magisk request. Installing the APK alone leaves the old module in place. For the ZIP, use Magisk → Modules → Install from storage and select the original ZIP.
2. Wait for confirmation that the module is staged, then reboot. The installer migrates the settings and updates the round-screen controller at boot. Allow initialization to finish and open “VPN 控制”.
3. Sign in to [UFI](http://192.168.0.1:2333/). Under “插件功能” (Plugins), disable the old VPN plugin and use “添加插件(.txt文件) → 提交” to import the new `U30ProVPN.txt`. Enable only the new plugin and reopen the page.
4. **Check before enabling VPN.** Confirm the saved subscription, cached nodes and selected node. The device management key is retained. The old release routed all destinations through the VPN group, so the upgrade selects Global mode. VPN stays off until you enable it. Then check connectivity and the exit from a Wi-Fi or USB client. Only fresh installs default to Rule mode.

## If the upgrade stops

- **Old controller reports an authorization error after installing only the new installer APK** — v1.3.0 can count the separate installer as another controller when matching package names. Check the status in your existing UFI panel. Keep the controller installed and leave trust records untouched.
- **Checks failed** — Keep the existing installation. Check the firmware, release, idle state and available storage. Do not delete files to bypass a check. Magisk can replace an already staged module with the same ID before the ZIP runs its own checks.
- **Timeout or unknown result** — Check Magisk for staging and wait for the current operation to finish. Do not run the installer again or switch to the other route.
- **Interrupted boot** — After Android finishes starting, reboot once more to resume a verifiable transaction. If the controller remains unavailable or your data is missing, stop and preserve the module, apps and private files. Share only the version, installation route, symptoms and redacted error category in [project issues](https://github.com/zj-yzj/u30pro-vpn-controller/issues).

Migration keeps the old runtime at `/data/adb/u30pro-vpn-pre-1.3.0-<original-instance-id>` on the device. This directory contains subscription data, node credentials and keys. It survives uninstall. **Never upload it, copy it to another device or use it to overwrite the current runtime.** Automatic rollback is not guaranteed. Android may refuse an APK downgrade. Do not uninstall the update or reflash the old ZIP to attempt recovery.
