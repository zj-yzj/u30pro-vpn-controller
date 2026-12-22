# 从 v1.3.0 升级，保留订阅和节点

[English](upgrade.en.md) · [项目首页](../README.md) · [下载 v2.2.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0) · [全新安装](install.md)

**不用卸载旧模块，也不用重新录入订阅。** 这条路径只适用于[官方 v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) 在[支持的 U30 Pro B23](install.md#安装前确认) 上完成的正常安装。请先确认旧版能正常打开。其他版本、改包、手工部署和未完成的安装暂时不支持，请保留现状。

**已安装 RC1 或 RC2？** 保留现有模块和同版插件，不要覆盖安装 v2.2.0。已装 RC2 的用户如需重新导入，请用 [RC2 专用插件](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt)。

目前只做了[主机模拟](testing.md)。如果这台设备是你唯一的联网方式，建议先等真机验证。升级期间 VPN 关闭，客户端可能直接联网。请暂停需要 VPN 的任务，保持供电和管理入口可用，另行妥善保管订阅原链接。

## 准备文件

1. 下载 [安装器 APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Installer.apk) 或 [Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Magisk.zip)，**二选一**。再下载同版 [UFI 插件](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN.txt) 和 [SHA256SUMS](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/SHA256SUMS)，按[下载说明](install.md#下载哪些文件)核对摘要。升级会校验并复用旧版的 Mihomo 核心。
2. **先关闭 VPN，再安装新版 APK 或 ZIP。** 在旧版点“关闭 VPN”，等状态显示已关闭，并确认没有正在执行的订阅更新、切换或测速。仅退出应用不会关闭 VPN。确认 Magisk 中旧模块已启用，没有待重启、更新或移除的操作。
3. 关闭旧插件页面。在升级重启完成前不要操作旧版。不要删除旧模块、圆屏控制应用或数据。

## 安装与核对

1. 在 **U30 Pro 本机**选择一种方式。用 APK 时，安装或更新“U30 Pro VPN 安装”，打开它，点“安装 / 升级”并按提示授予 Magisk 权限。只更新安装器 APK 不会更新模块。用 ZIP 时，打开 Magisk 模块页，从本地存储选择原始 ZIP。
2. 等待确认模块已暂存，然后重启一次。重启时完成数据迁移和圆屏应用更新。等系统初始化完成，打开“VPN 控制”。
3. 登录 [UFI](http://192.168.0.1:2333/)，在“插件功能”中停用旧版 VPN 插件，通过“添加插件(.txt文件) → 提交”导入这次下载的 `U30ProVPN.txt`。只启用新版，重新打开页面。
4. **先核对，再开启。** 对照原有订阅、缓存节点列表和选中节点。升级保留设备管理密钥。旧版所有流量都交给 VPN 组，新版对应“全局代理”。VPN 仍处于关闭状态。确认无误后手动开启，在连接热点或 USB 的客户端检查出口和联网。全新安装才默认使用“规则分流”。

## 如果升级没有完成

- **只更新了安装器后，旧圆屏显示未授权** — 旧版识别包名时可能把独立安装器也算作控制端。可通过已有 UFI 检查状态，不要删除控制应用或修改信任记录。
- **检查未通过** — 保留旧安装，核对固件、版本、VPN 状态和可用空间。不要通过删除文件绕过检查。Magisk 手动安装 ZIP 可能在项目检查前覆盖同 ID 的待安装内容。
- **超时或结果未知** — 先查看 Magisk 的暂存状态，等当前任务结束。不要重复刷入，也不要换另一个安装入口重试。
- **重启时中断** — 等系统就绪后可再重启一次，让安装器继续能核验的事务。如果控制端仍不可用或原有数据缺失，请先停止操作，保留模块、应用和私有文件。向[项目反馈](https://github.com/zj-yzj/u30pro-vpn-controller/issues)时只提供版本、安装入口、现象和脱敏错误类别。

迁移时旧运行目录会保存在设备的 `/data/adb/u30pro-vpn-pre-1.3.0-<原实例ID>`。其中含订阅、节点凭据和密钥，卸载后仍会保留。**请勿上传、跨设备复制或直接覆盖新版目录。** 保留目录不代表能够自动回退。Android 也可能拒绝降级已更新的 APK。请勿卸载新版或重刷旧包尝试恢复。
