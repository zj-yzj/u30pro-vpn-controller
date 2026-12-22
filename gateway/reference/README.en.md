# Android gateway reference

[简体中文](README.md) · [Project home](../../README.en.md)

This directory is for development. The `v2.2.0-rc.2` prerelease supports fresh installs and [upgrades from official v1.3.0](../../docs/upgrade.en.md) on matching U30 Pro B23 devices. Follow [Installation and recovery](../../docs/install.en.md) to choose an installer. Do not run copied templates directly on a device.

## Files

| File | Purpose |
| --- | --- |
| `control.sh` | Fixed start, stop, status and disable entry with supervisor identity checks and an explicit stop marker |
| `vpn-service.sh.in` | Checks the core and both mode configurations and manages TUN, routing, firewall rules, SFP and restarts |
| `service.sh.in` | Illustrates how the bridge and manager start after installation recovery |

The release entry is `release/module/service.sh`, which calls `u30setup boot`. See `web-manager/internal/installer/` for the journal, APK trust and installation recovery.

## Required digests

The [release build](../../release/build.ps1) renders the supervisor through [package.mjs](../../release/package.mjs). Each marker occurs once. Supply the SHA-256 of the final file bytes as 64 lowercase hexadecimal characters.

| Parameter | File |
| --- | --- |
| `@@MIHOMO_SHA256@@` | The verified, decompressed Mihomo executable from the local file or official download |
| `@@CONFIG_RULE_SHA256@@` | [config-rule.yaml](../../web-manager/device/config-rule.yaml) |
| `@@CONFIG_GLOBAL_SHA256@@` | [config-global.yaml](../../web-manager/device/config-global.yaml) |

[release/rules.json](../../release/rules.json) pins the three MRS files separately. The build checks them before packaging and the module installs them into `cache/rules/`. Review files, manifests and digests together after any change. Keep verification enabled.

## Explicit device assumptions

- Check the [device profile](../../docs/install.en.md#before-installation). Runtime root is `/data/adb/u30pro-vpn`. The module lives at `/data/adb/modules/codex_u30pro_vpn`.
- The device uses `br0`, `192.168.0.1/24` and IPv4 forwarding. SFP uses `/proc/net/sfp/enable` with an expected value of `1` before startup and after a normal stop.
- VPN uses TUN `U30VPN`, table 20131 and priorities 9490 and 9491. External Wi-Fi uses table 20132 and priorities 9500 and 9501. Check ownership before acting on any collision with dedicated `U30VPN` or `U30STA` chains.
- The device needs compatible `ip`, `iptables`, `ip6tables`, `stat`, `sha256sum`, `nohup`, `setsid` and `timeout` commands. Personal Wi-Fi also depends on USB tethering, `wlan0`, stock management, WPA control and DHCP. The release excludes personal routing exceptions and system tuning.
- Device keys, subscriptions, authentication digests and APK trust records stay local. The first installation starts with VPN off and an empty node list.

## Protection and measurements

`healthy()` checks the process, TUN, SFP and routing state. After a failure, the supervisor attempts to retain blocking rules and restart the core. Protection takes time to start on a cold boot. “待检查” means blocking has not been confirmed.

Both configurations use a file provider. `VPN` and `Auto` use manual selection, with `GLOBAL` pointing to `VPN`. Node tests run on request. Status refreshes do not trigger tests. Wi-Fi joins, exit checks and subscription updates can make network requests.

Disable VPN before using the stock WebUI. While VPN runs, the gateway restricts LAN access to management ports 80, 443, 8080 and 8443. UFI uses 2333. See [External Wi-Fi](../../docs/usage.en.md#external-wi-fi) for credential handling before uninstall and [Testing](../../docs/testing.en.md) for pending device checks.
