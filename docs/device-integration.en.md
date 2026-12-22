# Device integration boundary

[简体中文](device-integration.md) · [Project home](../README.en.md)

`v2.2.0-rc.2` supports fresh installs and [upgrades from official v1.3.0](upgrade.en.md) on U30 Pro B23 with working Magisk and UFI. See [Installation and recovery](install.en.md). End-to-end hardware acceptance is pending.

## Required environment

- Both model and device properties must equal `MU5358`, with `arm64-v8a`, API 35 and display ID `U30ProV1.0.0B23`. Magisk version code must be at least `28100` and SELinux must already be Permissive.
- The LAN uses `br0` at `192.168.0.1/24` with IPv4 forwarding enabled and an SFP baseline of `1`. Preflight checks the TUN, route tables 20131 and 20132, priorities 9490, 9491, 9500 and 9501, and dedicated VPN and external Wi-Fi chains for conflicts.
- UFI-TOOLS must have a working authenticated root API. During VPN use, LAN access to stock WebUI ports 80, 443, 8080 and 8443 is restricted. UFI remains on 2333.
- Personal Wi-Fi uplinks depend on `wlan0`, the vendor WPA control interface, the Magisk BusyBox DHCP client and USB tethering. The USB indicator reports link state only. Verify UFI access over USB before switching.

## Installation stages and recovery

The standalone Magisk ZIP and the ZIP in the Android installer are byte-identical. `u30setup` checks the device profile and file manifest. For fresh installs it verifies the [preloaded core](install.en.md#mihomo-core) or attempts to download the official asset if missing or inaccessible. Both paths check the compressed and decompressed files. After reboot, `release/module/service.sh` calls `u30setup boot` to stage and initialize a private runtime, install the control APK and record its identity.

- Runtime root is `/data/adb/u30pro-vpn`. On a fresh installation `webctl bootstrap` creates a device key and an empty provider with VPN off. Enabling with no nodes returns `not_configured`.
- Rule and Global use `config-rule.yaml` and `config-global.yaml` respectively. The module installs three rule sets from `payload/rules/` into `cache/rules/`. Subscription data and management keys are device-specific.
- Upgrades require the original v1.3.0 installation records, runtime and control app, with VPN off and no pending work. The installer verifies and reuses the existing Mihomo core. Migration at boot preserves the subscription, cached nodes, selection and management key. The only routing rule in v1.3.0 was `MATCH,VPN`, so upgrades use Global mode. VPN stays off.
- Treat the retained old runtime as a private backup. Only verifiable transactions can resume. Automatic rollback and APK downgrades are not guaranteed. Later boots use saved settings, with a window before protection is ready.
- For hotspot control, first save the device’s stock admin password through UFI on a trusted USB connection. `web/zte-web-auth` holds only an authentication digest with mode `0600`. The digest can authenticate to the stock service. Treat it as a password.
- External Wi-Fi objects cause uninstall to return `wifi_sta_active` and defer cleanup. Remove unwanted saved networks in external mode, restore the cellular hotspot, clear the authentication digest, then disable VPN. Vendor Wi-Fi profiles remain after removal. See [Uninstalling and retained data](install.en.md#uninstalling-and-retained-data).

## Native application trust

The installer is `com.codex.u30vpn.installer` and the control app is `com.codex.u30vpn`. Installation matches the exact controller package, checks the installed APK’s SHA-256, unique UID and path, then records its local identity. The bridge verifies the peer on each connection. Never copy a UID, private key or trust record from another device.

## Gateway adaptation

See the [gateway reference](../gateway/reference/README.en.md) before adapting the network layout. The release module performs ownership checks and installation recovery that copying a template alone would skip.

## Verification scope

Host tests use simulated controllers and synthetic data. See [Building](building.en.md) and [Testing](testing.en.md) for the scope of verification. This release excludes personal routing exceptions, system tuning, 802.1X and Windows companion scripts.
