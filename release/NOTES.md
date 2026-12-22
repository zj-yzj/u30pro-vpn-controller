# U30 Pro VPN Controller v2.2.0-rc.2

## 中文

**RC2 版本标识修订**　已经安装 RC2 模块的用户，请在 UFI 停用旧插件，重新导入 [U30ProVPN.txt](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt) 并刷新页面。页眉会显示 `v2.2 RC2`，订阅和节点保持原样。请勿覆盖刷入同版模块。

重打包还修正了 `webbridge version` 的输出。单独更换插件不会更新已安装的桥接程序。圆屏 APK、分流配置和网络行为不变。请用本页最新的 `SHA256SUMS` 校验新下载的文件。

**已安装官方 v1.3.0 的用户可以原地升级，无需卸载或重新输入订阅。** 本版也支持已 root 的 MU5358 / U30 Pro B23 全新安装。暂不支持从 RC1、手动部署或修改过的版本升级。

本次重打包使用[源码提交 cf2d2b6](https://github.com/zj-yzj/u30pro-vpn-controller/tree/cf2d2b65d15a2453338c296672ccbe18b7d0b618)（[下载源码 ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/archive/cf2d2b65d15a2453338c296672ccbe18b7d0b618.zip)），与 `release-manifest.json` 的 `sourceCommit` 一致。原 RC2 标签保留，GitHub 自动生成的 Source code 附件仍对应首次发布。

### 2.2 可以怎么用

**出门开 5G 热点，回到桌边可以换一条上网线路。** 用数据线把 U30 Pro 接到电脑，确认能通过 USB 打开 UFI。在「外接 Wi-Fi」保存原厂管理密码，进入外接模式、扫描并连接个人 Wi-Fi。此时随身热点关闭，电脑通过 USB 上网。这是实验功能，暂不支持 802.1X。

![UFI 离线预览，扫描附近 Wi-Fi 并选择是否恢复热点](https://raw.githubusercontent.com/zj-yzj/u30pro-vpn-controller/d62f4e11cb2641bf8f71f808182da7a0eb2cf662/docs/assets/wifi-choices.png)

- **上行切换**　圆屏「设备」可切回「5G+热点」或「5G纯USB」。首次选网、输入密码和移除已保存的网络在网页完成。
- **双模式选点**　规则分流和全局代理各记一个手选节点。全新安装默认分流，v1.3.0 升级沿用全局代理。
- **设备和出口**　查看 USB、电量和温度，按需检测当前出口是否连通。网页「手动测速」测整组，圆屏左滑只测一个节点。刷新状态不会触发测速。

[外接 Wi-Fi 配网图解](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/usage.md#外接-wi-fi) · [圆屏示意图](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/assets/native-ui.svg) · [双模式对照](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/usage.md#规则分流和全局代理)

网页截图来自离线模拟。

### [v1.3.0 升级指南](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/upgrade.md)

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

本版不含个人上行规则、系统调优脚本或 Windows 配套工具。

**卸载前**，请在面板中忘记不再需要的外接网络，恢复热点，清除已保存的原厂认证信息，再关闭 VPN。卸载不会自动清除已保存的无线网络。

用 `SHA256SUMS` 核对下载文件。`APK-CERTIFICATE.txt` 提供签名证书指纹，`release-manifest.json` 记录构建来源、双模式配置和规则文件的 SHA-256。

[设备准备](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/setup.md) · [安装与恢复](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/install.md) · [使用说明](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/usage.md)

## English

**RC2 version label fix** — If the RC2 module is already installed, disable the old plugin in UFI, import the updated [U30ProVPN.txt](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt) and reload the page. The header now shows `v2.2 RC2`. Your subscription and nodes stay in place. Do not flash the same module again.

The rebuilt packages also correct the output of `webbridge version`. Replacing only the plugin leaves the installed bridge untouched. The round-screen APK, routing profiles and network behavior are unchanged. Check new downloads against the current `SHA256SUMS`.

**Upgrade an official v1.3.0 installation in place, keeping the subscription and selected node.** Fresh installs on rooted MU5358 / U30 Pro B23 devices are also supported. RC1, modified and manual deployments cannot be upgraded with this build.

The rebuilt files use [commit cf2d2b6](https://github.com/zj-yzj/u30pro-vpn-controller/tree/cf2d2b65d15a2453338c296672ccbe18b7d0b618) ([source ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/archive/cf2d2b65d15a2453338c296672ccbe18b7d0b618.zip)), recorded as `sourceCommit` in `release-manifest.json`. The original RC2 tag and GitHub’s automatic source archives still point to the first build.

### What you can do in 2.2

**Use cellular on the go, then join an existing Wi-Fi network at your desk.** Confirm you can reach UFI over a USB data cable. In “外接 Wi-Fi”, save the stock admin password, enter external mode, scan and join a personal network. The hotspot turns off and your computer connects over USB. This experimental mode does not support 802.1X.

![Offline UFI preview showing network selection and two ways back to cellular](https://raw.githubusercontent.com/zj-yzj/u30pro-vpn-controller/d62f4e11cb2641bf8f71f808182da7a0eb2cf662/docs/assets/wifi-choices.png)

- **Switch uplinks.** Use the round screen to return to cellular with the hotspot on or USB only. Use UFI to choose the first network, enter passwords and forget saved networks.
- **Remember two selections.** Rule and Global each keep a separate node. Fresh installs start in Rule mode. Upgrades from v1.3.0 start in Global mode.
- **Check your connection.** View USB status, charge and temperatures. Check exit connectivity on demand, run a full latency test in UFI or swipe left to test one node on the device. Refresh reads the last results.

[Wi-Fi walkthrough](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/usage.en.md#external-wi-fi) · [Round-screen illustration](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/assets/native-ui.svg) · [Compare modes](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/usage.en.md#rule-and-global-modes)

Screenshots use simulated data.

### [Upgrade from v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/upgrade.en.md)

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

Use the plugin and package from the same release. This build excludes personal uplink rules, system tuning and Windows companion tools.

**Before uninstalling**, forget any saved external networks you want removed in the panel, restore the hotspot, clear the saved stock login and switch off VPN. Uninstalling does not erase saved wireless networks automatically.

Verify downloads with `SHA256SUMS`. See `APK-CERTIFICATE.txt` for the signing certificate fingerprint and `release-manifest.json` for build provenance and SHA-256 digests of both mode configurations and the rule sets.

[Device preparation](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/setup.en.md) · [Installation and recovery](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/install.en.md) · [Usage](https://github.com/zj-yzj/u30pro-vpn-controller/blob/cf2d2b65d15a2453338c296672ccbe18b7d0b618/docs/usage.en.md)
