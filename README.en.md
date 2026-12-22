# U30 Pro VPN Controller

[中文](README.md) · [Upgrade from v1.3.0](docs/upgrade.en.md) · [Release candidate](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0-rc.2) · [Stable v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) · [Installation and recovery](docs/install.en.md)

Run VPN on a rooted ZTE U30 Pro. Choose a node on the round screen and share the connection with hotspot or USB clients. **In 2.2, the U30 Pro can also join an existing Wi-Fi network and feed a computer over USB-C.**

> **v2.2.0-rc.2** · MU5358 / B23 only. Fresh installs and [in-place upgrades from stock v1.3.0](docs/upgrade.en.md) are supported. Turn VPN off before upgrading and keep the old installation. RC1 and custom builds are excluded. [Host tests passed, hardware testing is pending.](docs/testing.en.md)

[First installation](#first-installation) · [Wi-Fi setup](docs/usage.en.md#external-wi-fi) · [Node tests](docs/usage.en.md#node-selection-and-manual-measurements) · [Subscriptions](docs/usage.en.md#subscriptions)

## Three ways to connect

![Diagram of an existing wireless network feeding a U30 Pro with its hotspot off and a laptop connected by USB-C](docs/assets/overview.svg)

| What you need | Internet source | How clients connect |
| --- | --- | --- |
| Share mobile data on the go | Cellular | U30 Pro hotspot or USB |
| Connect just your laptop | Cellular | USB only, hotspot off |
| Use an existing network at your desk | Personal Wi-Fi · experimental | USB only, hotspot off |

### Join an external Wi-Fi network

First connect a USB data cable and make sure the computer can open [UFI](http://192.168.0.1:2333/) over USB. **Entering external Wi-Fi mode turns off the hotspot.** In **外接 Wi-Fi**, save the stock admin password, enter external mode, then scan, choose a network and connect. Basic VPN use does not require saving this password. Enterprise 802.1X is unsupported.

![UFI preview with sample networks, signal strength, security type and two buttons for returning to cellular](docs/assets/wifi-choices.png)

Check the active uplink, signal and inbound isolation status in UFI. To leave, choose **5G+热点** on the round screen to restore the hotspot, or **5G纯USB** to stay on USB only. [Step-by-step screenshots](docs/usage.en.md#external-wi-fi)

## On the round screen

![Illustrated 2.2 screens showing mode selection, the Device page and a single-node latency test](docs/assets/native-ui.svg)

- **Home** switches between Rule and Global. Each mode remembers its own node. Rule lets local and matching mainland traffic go direct. Global sends client traffic through the VPN group by default.
- **设备 (Device)** shows the uplink, USB status, battery and temperature when available. Tap **检测出口连通** to check HTTPS connectivity through the current exit.
- **节点 (Nodes)** lets you swipe left on a node and tap **测速** to measure its latency without switching exits. The bottom button tests the list. Refresh reads existing results. There are no scheduled full-list tests.
- **更多 (More)** updates a saved subscription and sets up the [draggable home shortcut](docs/usage.en.md#home-overlay-shortcut). Closing the panel leaves VPN running.

## In the UFI web panel

![Preview of an external Wi-Fi uplink, USB, battery status, Global mode and a successful exit check](docs/assets/vpn-global.png)

The preview shows **Global mode** using a Tokyo node over an external Wi-Fi connection. The green 204 result is an exit connectivity check. To compare nodes, open **节点 → 手动测速**. Use **订阅** to save or update an HTTPS subscription.

[Compare routing modes](docs/usage.en.md#rule-and-global-modes) · [Browse and test nodes](docs/assets/vpn-nodes.png) · [See the subscription panel](docs/assets/vpn-subscription.png)

*The round screens are illustrations. UFI screenshots use the offline preview and fictional data. The controls are in Chinese.*

## First installation

Check for **U30ProV1.0.0B23**, Android API 35, arm64-v8a, working Magisk 28.1 or later, UFI-TOOLS, and an existing SELinux Permissive environment. Other firmware is unsupported. Review [all prerequisites](docs/install.en.md) and [device preparation](docs/setup.en.md) first. Neither package roots the device or flashes firmware.

**RC2 is already installed?** [Replace just the UFI plugin](docs/usage.en.md#before-using-a-device) for the corrected badge. Do not reinstall the module.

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

## Before connecting clients

After a reboot, wait for the gateway to start. Early boot traffic may be unprotected. When VPN is running, some stock WebUI ports are restricted. UFI remains available on port 2333. [Using the web panel](docs/usage.en.md#ufi-web-panel)

## Data and support

The device stores subscriptions, nodes and optional Wi-Fi settings. Treat the saved stock login digest as a credential. Keep logs, QR codes, backups, device files and unredacted screenshots private. Before uninstalling, forget unwanted Wi-Fi profiles, restore the hotspot, clear the saved stock login and switch VPN off. See [removal and recovery](docs/install.en.md).

[Usage](docs/usage.en.md) · [FAQ](docs/faq.en.md) · [Issues](https://github.com/zj-yzj/u30pro-vpn-controller/issues) · [Build](docs/building.en.md) · [Architecture](docs/architecture.en.md) · [Porting](docs/device-integration.en.md) · [Contributing](CONTRIBUTING.md)

Original code and documentation use [MIT](LICENSE). Third-party software and rule data retain their own licenses. See the [notices](THIRD_PARTY_NOTICES.md).
