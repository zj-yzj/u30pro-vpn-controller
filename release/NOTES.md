# U30 Pro VPN Controller v2.2.0-rc.2

## 中文

**已安装官方 v1.3.0 的用户可以原地升级，无需卸载或重新输入订阅。** 本版也支持已 root 的 MU5358 / U30 Pro B23 全新安装。暂不支持从 RC1、手动部署或修改过的版本升级。

### [v1.3.0 升级指南](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/upgrade.md)

1. 妥善保存订阅原链接，暂停依赖 VPN 的任务。**安装前先在旧版关闭 VPN**，等订阅更新和测速结束，关闭旧插件页面。升级期间客户端可能直连。
2. 选择下方 APK 或 Magisk ZIP 之一。在 U30 Pro 上打开新版安装器，点“安装 / 升级”，或用 Magisk 安装 ZIP。升级会校验并复用原有核心。确认已暂存后重启，完成前不要修改设置。
3. 在 UFI 停用旧插件，导入同版 U30ProVPN.txt。检查订阅、节点列表和当前选择。升级保留原来的全局代理行为，VPN 仍处于关闭状态，确认后手动开启。

旧运行目录会留在设备的私有备份中，包含订阅和密钥，请勿上传。中断后可重启一次继续，不能保证 APK 降级或自动回退。安装和升级均已通过主机模拟，仍待 B23 真机验收。

### 全新安装

设备需运行 Android API 35、arm64-v8a 和 Magisk 28.1 或更高版本，SELinux 已为 Permissive，且已有可用的 UFI-TOOLS。全新安装默认联网获取约 21.9 MB 的官方 Mihomo 核心。设备无法直接下载时，可提前将[同版本官方压缩包](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz)原样放在设备的下载目录 `/sdcard/Download/`。安装器优先读取此文件，校验失败会停止。请使用同一候选版的插件和安装包。

| 文件 | 用途 |
| --- | --- |
| `U30ProVPN-2.2.0-rc.2-Magisk.zip` | 入口一，在设备上的 Magisk 中选择本地安装 |
| `U30ProVPN-2.2.0-rc.2-Installer.apk` | 入口二，在设备上打开并授予 root，安装内嵌的同一模块 |
| `U30ProVPN.txt` | 两种入口共用的 UFI 网页插件，用于录入订阅和管理设备 |

选择一个安装入口，重启后在 UFI 中导入插件。全新安装时 VPN 关闭，节点列表为空。保存自己的订阅后再开启 VPN。规则分流和全局模式分别记住你手动选择的节点。可在圆屏节点页手动测速，左滑节点可单独测速。

**热点与外接 Wi-Fi**　 先接好 USB 数据线，确认电脑能通过 USB 打开 UFI，在网页的“外接 Wi-Fi”中保存本机原厂管理密码。切换为外接 Wi-Fi 时设备会关闭自身热点，电脑通过 USB 联网。仅支持个人网络，本版不支持 802.1X。发行包不含个人上行规则、系统调优脚本或 Windows 配套工具。

**卸载前**，请在面板中忘记不再需要的外接网络，恢复热点，清除已保存的原厂认证信息，再关闭 VPN。卸载不会自动清除已保存的无线网络。

用 `SHA256SUMS` 核对下载文件。`APK-CERTIFICATE.txt` 提供签名证书指纹，`release-manifest.json` 记录构建来源、双模式配置和规则文件的 SHA-256。

[设备准备](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/setup.md) · [安装与恢复](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/install.md) · [使用说明](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/usage.md)

## English

**Upgrade an official v1.3.0 installation in place, keeping the subscription and selected node.** Fresh installs on rooted MU5358 / U30 Pro B23 devices are also supported. RC1, modified and manual deployments cannot be upgraded with this build.

### [Upgrade from v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/upgrade.en.md)

1. Keep your subscription URL somewhere safe. Pause tasks that require VPN. **Turn VPN off in the old version before installing anything**, wait for active jobs to finish and close the plugin page. Clients may connect directly during the upgrade.
2. Use either the installer APK or the Magisk ZIP on the hotspot. Open the installer and tap “安装 / 升级” or install the ZIP in Magisk. The upgrade verifies and reuses the existing core. Wait for staging to finish, then reboot without changing settings.
3. Disable the old UFI plugin and import the matching U30ProVPN.txt. Verify the subscription, node list and selection. Global mode preserves the previous routing behavior. Enable VPN manually when ready.

The old runtime stays in a private backup on the device. It contains secrets. Never upload it. One reboot can resume an interrupted upgrade. Automatic rollback and APK downgrade are not guaranteed. Fresh installation and migration have passed host simulations and still need B23 hardware testing.

### Fresh install

The device must already run Android API 35 on arm64-v8a with Magisk 28.1 or later, SELinux in Permissive mode and working UFI-TOOLS. A fresh installation downloads the official Mihomo core by default. For offline preparation, place the [original upstream archive](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz) in `/sdcard/Download/` on the hotspot. The installer checks its size and hashes before use.

| File | Purpose |
| --- | --- |
| `U30ProVPN-2.2.0-rc.2-Magisk.zip` | Option 1. Install the local ZIP in Magisk on the device. |
| `U30ProVPN-2.2.0-rc.2-Installer.apk` | Option 2. Open the installer on the device and grant root to install the same embedded module. |
| `U30ProVPN.txt` | UFI web plugin for both options. Use it to enter your subscription and manage the device. |

Choose one installation option, reboot and import the plugin in UFI. A fresh install starts with VPN off and an empty node list. Save your own subscription before enabling VPN. Rule and Global modes remember your manual node choices separately. Run latency checks from the round screen’s node list or swipe left on a node for a single check.

**Hotspot and external Wi-Fi** Connect a USB data cable, confirm that the computer can reach UFI over USB and save this device’s stock admin password in the “外接 Wi-Fi” tab. Joining external Wi-Fi turns off the hotspot and shares the connection over USB. Personal networks only. Use the plugin and package from the same release. This build excludes 802.1X, personal uplink rules, system tuning and Windows companion tools.

**Before uninstalling**, forget any saved external networks you want removed in the panel, restore the hotspot, clear the saved stock login and switch off VPN. Uninstalling does not erase saved wireless networks automatically.

Verify downloads with `SHA256SUMS`. See `APK-CERTIFICATE.txt` for the signing certificate fingerprint and `release-manifest.json` for build provenance and SHA-256 digests of both mode configurations and the rule sets.

[Device preparation](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/setup.en.md) · [Installation and recovery](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/install.en.md) · [Usage](https://github.com/zj-yzj/u30pro-vpn-controller/blob/v2.2.0-rc.2/docs/usage.en.md)
