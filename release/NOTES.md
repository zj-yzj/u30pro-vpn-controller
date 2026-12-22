# U30 Pro VPN Controller v2.2.0-rc.1

## 中文

**候选版，仅供已 root 的 MU5358 / U30 Pro B23 全新安装。** 验证范围为主机测试、打包与签名校验。尚未在实机上完成全新安装和联网验收。已有安装请保留现状，本版没有覆盖升级或配置迁移流程。

设备需运行 Android API 35、arm64-v8a 和 Magisk 28.1 或更高版本，SELinux 已为 Permissive，且已有可用的 UFI-TOOLS。默认联网获取约 21.9 MB 的官方 Mihomo 核心。设备无法直接下载时，可提前将[同版本官方压缩包](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz)原样放在设备的下载目录 `/sdcard/Download/`。安装器优先读取此文件，校验失败会停止。请使用同一候选版的插件和安装包。

| 文件 | 用途 |
| --- | --- |
| `U30ProVPN-2.2.0-rc.1-Magisk.zip` | 入口一，在设备上的 Magisk 中选择本地安装 |
| `U30ProVPN-2.2.0-rc.1-Installer.apk` | 入口二，在设备上打开并授予 root，安装内嵌的同一模块 |
| `U30ProVPN.txt` | 两种入口共用的 UFI 网页插件，用于录入订阅和管理设备 |

选择一个安装入口，重启后在 UFI 中导入插件。初始 VPN 关闭，节点列表为空。保存自己的订阅后再开启 VPN。规则分流和全局模式分别记住你手动选择的节点。可在圆屏节点页手动测速，左滑节点可单独测速。

**热点与外接 Wi-Fi**　 先接好 USB 数据线，确认电脑能通过 USB 打开 UFI，在网页的“外接 Wi-Fi”中保存本机原厂管理密码。切换为外接 Wi-Fi 时设备会关闭自身热点，电脑通过 USB 联网。仅支持个人网络，本版不支持 802.1X。发行包不含个人上行规则、系统调优脚本或 Windows 配套工具。

**卸载前**，请在面板中忘记不再需要的外接网络，恢复热点，清除已保存的原厂认证信息，再关闭 VPN。卸载不会自动清除已保存的无线网络。

用 `SHA256SUMS` 核对下载文件。`APK-CERTIFICATE.txt` 提供签名证书指纹，`release-manifest.json` 记录构建来源、双模式配置和规则文件的 SHA-256。

[设备准备](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.1/docs/setup.md) · [安装与恢复](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.1/docs/install.md) · [使用说明](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.1/docs/usage.md)

## English

**Release candidate for fresh installations on rooted MU5358 / U30 Pro B23 devices only.** Verification covers host tests, packaging and signature checks. A clean installation and connectivity on real hardware remain unverified. Keep any existing installation in place. This build has no in-place upgrade or configuration migration path.

The device must already run Android API 35 on arm64-v8a with Magisk 28.1 or later, SELinux in Permissive mode and working UFI-TOOLS. Installation downloads the official Mihomo core by default. For offline preparation, place the [original upstream archive](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz) in `/sdcard/Download/` on the hotspot. The installer checks its size and hashes before use.

| File | Purpose |
| --- | --- |
| `U30ProVPN-2.2.0-rc.1-Magisk.zip` | Option 1. Install the local ZIP in Magisk on the device. |
| `U30ProVPN-2.2.0-rc.1-Installer.apk` | Option 2. Open the installer on the device and grant root to install the same embedded module. |
| `U30ProVPN.txt` | UFI web plugin for both options. Use it to enter your subscription and manage the device. |

Choose one installation option, reboot and import the plugin in UFI. VPN starts off with an empty node list. Save your own subscription before enabling VPN. Rule and Global modes remember your manual node choices separately. Run latency checks from the round screen’s node list or swipe left on a node for a single check.

**Hotspot and external Wi-Fi** Connect a USB data cable, confirm that the computer can reach UFI over USB and save this device’s stock admin password in the “外接 Wi-Fi” tab. Joining external Wi-Fi turns off the hotspot and shares the connection over USB. Personal networks only. Use the plugin and package from the same release. This build excludes 802.1X, personal uplink rules, system tuning and Windows companion tools.

**Before uninstalling**, forget any saved external networks you want removed in the panel, restore the hotspot, clear the saved stock login and switch off VPN. Uninstalling does not erase saved wireless networks automatically.

Verify downloads with `SHA256SUMS`. See `APK-CERTIFICATE.txt` for the signing certificate fingerprint and `release-manifest.json` for build provenance and SHA-256 digests of both mode configurations and the rule sets.

[Device preparation](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.1/docs/setup.en.md) · [Installation and recovery](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.1/docs/install.en.md) · [Usage](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.1/docs/usage.en.md)
