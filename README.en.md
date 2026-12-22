# U30 Pro VPN Controller

[中文](README.md) · [Upgrade from v1.3.0](docs/upgrade.en.md) · [Release candidate](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0-rc.2) · [Stable v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) · [Installation and recovery](docs/install.en.md)

Switch VPN on the ZTE U30 Pro’s round screen, select a node, or import your subscription through UFI on a phone or computer. Hotspot and USB clients share the gateway. Rule and Global modes remember your choices separately. The controls are in Chinese.

> **Already on the official v1.3.0? [Upgrade to v2.2.0-rc.2](docs/upgrade.en.md) without uninstalling.** Turn VPN off, install the update, reboot and replace the UFI plugin. The upgrade keeps your subscription and node choice, selects Global mode and leaves VPN off.
>
> This prerelease supports fresh installs and upgrades from unmodified v1.3.0 on rooted MU5358 / B23 devices. It cannot upgrade rc.1 or private builds. Host simulations do not cover real hardware. [Test coverage](docs/testing.en.md)

![Round-screen and web controls](docs/assets/overview.svg)

## First installation

Check for **U30ProV1.0.0B23**, Android API 35, arm64-v8a, working Magisk 28.1 or later, UFI-TOOLS, and an existing SELinux Permissive environment. Other firmware is unsupported. Review [all prerequisites](docs/install.en.md) and [device preparation](docs/setup.en.md) first. Neither package roots the device or flashes firmware.

**Pick one installer and download the web plugin.** Both entry points use the same module.

| Download | How to use it |
| --- | --- |
| [Installer APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN-2.2.0-rc.2-Installer.apk) | Recommended for first use. Open on the U30 Pro and grant the requested Magisk permission |
| [Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN-2.2.0-rc.2-Magisk.zip) | Alternatively, install the intact ZIP from the Modules tab in Magisk |
| [UFI plugin](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt) | Required for either installer. Import `U30ProVPN.txt` after rebooting |
| [SHA256SUMS](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/SHA256SUMS) | Verify downloads using the [installation guide](docs/install.en.md) |

If the hotspot cannot reach GitHub, place the [original Mihomo archive](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz) in `/sdcard/Download/` **on the hotspot itself**. Keep the exact filename. The installer tries a download if the file is missing or access is denied. A checksum failure stops installation. [Offline preparation](docs/install.en.md#mihomo-core)

1. Verify the files and run one installer. Reboot after the module is staged. VPN starts off.
2. Connect to the U30 Pro over a trusted link, sign in to [UFI](http://192.168.0.1:2333/), then import the plugin under “插件功能 → 添加插件(.txt文件) → 提交”.
3. In “订阅” (Subscription), enter your own HTTPS URL on port 443 or 8443 and choose “保存并更新” (Save and update). No subscription or account is bundled.
4. Pick a node and tap “开启 VPN”. Wait for “运行中” (Running) before testing a client. Open the round-screen controls from the installer or the Magisk module’s Action button.

## Everyday use

- Fresh installations default to **Rule mode**. Local and matching mainland traffic can go direct. In **Global mode**, clients use the VPN group by default.
- Swipe left on a node and tap “测速” for its latency. The bottom button tests the whole list. Results are in milliseconds. No scheduled full-list tests run.
- Check the exit on demand from “设备” (Device). Protection during early boot is not guaranteed.
- VPN mode restricts several stock WebUI ports. UFI stays on port 2333. Only switch VPN off for the stock interface when direct traffic is acceptable.
- **Optional personal Wi-Fi uplink** is experimental. Confirm UFI access over a USB data cable, then save your device’s stock admin password under “外接 Wi-Fi”. Joining an external network turns the hotspot off. Basic VPN use does not require saving this password in the plugin. Enterprise 802.1X is unsupported.

![Round-screen gestures](docs/assets/native-ui.svg)

<details>
<summary>Web controls with synthetic data</summary>

![UFI preview](docs/assets/web-preview.png)

</details>

## Data and support

The device stores subscriptions, nodes and optional Wi-Fi settings. Treat the saved stock login digest as a credential. Keep logs, QR codes, backups, device files and unredacted screenshots private. Before uninstalling, forget unwanted Wi-Fi profiles, restore the hotspot, clear the saved stock login and switch VPN off. See [removal and recovery](docs/install.en.md).

[Usage](docs/usage.en.md) · [FAQ](docs/faq.en.md) · [Issues](https://github.com/zj-yzj/u30pro-vpn-controller/issues) · [Build](docs/building.en.md) · [Architecture](docs/architecture.en.md) · [Porting](docs/device-integration.en.md) · [Contributing](CONTRIBUTING.md)

Original code and documentation use [MIT](LICENSE). Third-party software and rule data retain their own licenses. See the [notices](THIRD_PARTY_NOTICES.md).
