# U30 Pro VPN Controller v2.2.0

## 中文

**v2.2.0 正式版适用于已 root 的中兴 U30 Pro（MU5358 / B23）。** 支持全新安装，以及从未修改的官方 v1.3.0 保留订阅和节点升级。安装和升级已通过主机模拟，尚未在 B23 真机上完成全流程验证。[测试范围](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/testing.md)

下载 [本机安装器 APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Installer.apk) 或 [Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Magisk.zip)，二选一。两种入口都需要 [UFI 网页插件](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN.txt)。[核对 SHA-256](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/SHA256SUMS)

**已装 RC1、RC2、改包或手动部署的用户请保留现状。** 安装器不支持从这些版本覆盖升级，勿先卸载或混用不同版本的插件。正式版沿用 RC2 的网络行为，网页角标显示 `v2.2`。

### 2.2 可以怎么用

**出门开 5G 热点，回到桌边可以换一条上网线路。** 用数据线把 U30 Pro 接到电脑，确认能通过 USB 打开 UFI。在「外接 Wi-Fi」保存原厂管理密码，进入外接模式、扫描并连接个人 Wi-Fi。此时随身热点关闭，电脑通过 USB 上网。这是实验功能，暂不支持 802.1X。

![UFI 离线预览，扫描附近 Wi-Fi 并选择是否恢复热点](https://raw.githubusercontent.com/zj-yzj/u30pro-vpn-controller/v2.2.0/docs/assets/wifi-choices.png)

- **上行切换**　圆屏「设备」可切回「5G+热点」或「5G纯USB」。首次选网、输入密码和移除已保存的网络在网页完成。
- **双模式选点**　规则分流和全局代理各记一个手选节点。全新安装默认分流，v1.3.0 升级沿用全局代理。
- **设备和出口**　查看 USB、电量和温度，按需检测当前出口是否连通。网页「手动测速」测整组，圆屏左滑只测一个节点。刷新状态不会触发测速。

[外接 Wi-Fi 配网图解](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/usage.md#外接-wi-fi) · [圆屏示意图](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/assets/native-ui.svg) · [双模式对照](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/usage.md#规则分流和全局代理)

网页截图来自离线模拟。

### [v1.3.0 升级指南](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/upgrade.md)

1. 妥善保存订阅原链接，暂停依赖 VPN 的任务。**安装前先在旧版关闭 VPN**，等订阅更新和测速结束，关闭旧插件页面。升级期间客户端可能直连。
2. 选择下方 APK 或 Magisk ZIP 之一。在 U30 Pro 上打开新版安装器，点“安装 / 升级”，或用 Magisk 安装 ZIP。升级会校验并复用原有核心。确认已暂存后重启，完成前不要修改设置。
3. 在 UFI 停用旧插件，导入同版 U30ProVPN.txt。检查订阅、节点列表和当前选择。升级保留原来的全局代理行为，VPN 仍处于关闭状态，确认后手动开启。

旧运行目录会留在设备的私有备份中，包含订阅和密钥，请勿上传。中断后可重启一次继续，不能保证 APK 降级或自动回退。

### 全新安装

设备需运行 Android API 35、arm64-v8a 和 Magisk 28.1 或更高版本，SELinux 已为 Permissive，且已有可用的 UFI-TOOLS。全新安装默认联网获取约 21.9 MB 的官方 Mihomo 核心。设备无法直接下载时，可提前将[同版本官方压缩包](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz)原样放在设备的下载目录 `/sdcard/Download/`。安装器优先读取此文件，校验失败会停止。请使用同一版本的插件和安装包。

| 文件 | 用途 |
| --- | --- |
| `U30ProVPN-2.2.0-Magisk.zip` | 入口一，在设备上的 Magisk 中选择本地安装 |
| `U30ProVPN-2.2.0-Installer.apk` | 入口二，在设备上打开并授予 root，安装内嵌的同一模块 |
| `U30ProVPN.txt` | 两种入口共用的 UFI 网页插件，用于录入订阅和管理设备 |

选择一个安装入口，重启后在 UFI 中导入插件。全新安装时 VPN 关闭，节点列表为空。保存自己的订阅后再开启 VPN。规则分流和全局模式分别记住你手动选择的节点。可在圆屏节点页手动测速，左滑节点可单独测速。

本版不含个人上行规则、系统调优脚本或 Windows 配套工具。

**卸载前**，请在面板中忘记不再需要的外接网络，恢复热点，清除已保存的原厂认证信息，再关闭 VPN。卸载不会自动清除已保存的无线网络。

用 `SHA256SUMS` 核对下载文件。`APK-CERTIFICATE.txt` 提供签名证书指纹，`release-manifest.json` 记录构建来源、双模式配置和规则文件的 SHA-256。

[设备准备](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/setup.md) · [安装与恢复](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/install.md) · [使用说明](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/usage.md)

## English

**v2.2.0 is for rooted ZTE U30 Pro (MU5358 / B23) devices.** It supports fresh installation and in-place migration from unmodified v1.3.0, preserving subscriptions and node choices. Host simulations passed. End-to-end testing on B23 hardware is still pending. [Test coverage](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/testing.en.md)

Choose the [installer APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Installer.apk) or [Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Magisk.zip) and download the [UFI plugin](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN.txt) for either route. [SHA-256 checksums](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/SHA256SUMS)

**Keep existing RC1, RC2, manual or modified installations in place.** There is no upgrade path from those builds. Do not uninstall or mix plugins across versions. Routing behavior is unchanged from RC2. The web badge reads v2.2.

### What you can do in 2.2

**Use cellular on the go, then join an existing Wi-Fi network at your desk.** Confirm you can reach UFI over a USB data cable. In “外接 Wi-Fi”, save the stock admin password, enter external mode, scan and join a personal network. The hotspot turns off and your computer connects over USB. This experimental mode does not support 802.1X.

![Offline UFI preview showing network selection and two ways back to cellular](https://raw.githubusercontent.com/zj-yzj/u30pro-vpn-controller/v2.2.0/docs/assets/wifi-choices.png)

- **Switch uplinks.** Use the round screen to return to cellular with the hotspot on or USB only. Use UFI to choose the first network, enter passwords and forget saved networks.
- **Remember two selections.** Rule and Global each keep a separate node. Fresh installs start in Rule mode. Upgrades from v1.3.0 start in Global mode.
- **Check your connection.** View USB status, charge and temperatures. Check exit connectivity on demand, run a full latency test in UFI or swipe left to test one node on the device. Refresh reads the last results.

[Wi-Fi walkthrough](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/usage.en.md#external-wi-fi) · [Round-screen illustration](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/assets/native-ui.svg) · [Compare modes](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/usage.en.md#rule-and-global-modes)

Screenshots use simulated data.

### [Upgrade from v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/upgrade.en.md)

1. Keep your subscription URL somewhere safe. Pause tasks that require VPN. **Turn VPN off in the old version before installing anything**, wait for active jobs to finish and close the plugin page. Clients may connect directly during the upgrade.
2. Use either the installer APK or the Magisk ZIP on the hotspot. Open the installer and tap “安装 / 升级” or install the ZIP in Magisk. The upgrade verifies and reuses the existing core. Wait for staging to finish, then reboot without changing settings.
3. Disable the old UFI plugin and import the matching U30ProVPN.txt. Verify the subscription, node list and selection. Global mode preserves the previous routing behavior. Enable VPN manually when ready.

The old runtime stays in a private backup on the device. It contains secrets. Never upload it. One reboot can resume an interrupted upgrade. Automatic rollback and APK downgrade are not guaranteed.

### Fresh install

The device must already run Android API 35 on arm64-v8a with Magisk 28.1 or later, SELinux in Permissive mode and working UFI-TOOLS. A fresh installation downloads the official Mihomo core by default. For offline preparation, place the [original upstream archive](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz) in `/sdcard/Download/` on the hotspot. The installer checks its size and hashes before use.

| File | Purpose |
| --- | --- |
| `U30ProVPN-2.2.0-Magisk.zip` | Option 1. Install the local ZIP in Magisk on the device. |
| `U30ProVPN-2.2.0-Installer.apk` | Option 2. Open the installer on the device and grant root to install the same embedded module. |
| `U30ProVPN.txt` | UFI web plugin for both options. Use it to enter your subscription and manage the device. |

Choose one installation option, reboot and import the plugin in UFI. A fresh install starts with VPN off and an empty node list. Save your own subscription before enabling VPN. Rule and Global modes remember your manual node choices separately. Run latency checks from the round screen’s node list or swipe left on a node for a single check.

Use the plugin and package from the same release. This build excludes personal uplink rules, system tuning and Windows companion tools.

**Before uninstalling**, forget any saved external networks you want removed in the panel, restore the hotspot, clear the saved stock login and switch off VPN. Uninstalling does not erase saved wireless networks automatically.

Verify downloads with `SHA256SUMS`. See `APK-CERTIFICATE.txt` for the signing certificate fingerprint and `release-manifest.json` for build provenance and SHA-256 digests of both mode configurations and the rule sets.

[Device preparation](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/setup.en.md) · [Installation and recovery](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/install.en.md) · [Usage](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0/docs/usage.en.md)
