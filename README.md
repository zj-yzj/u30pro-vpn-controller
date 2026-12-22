# U30 Pro VPN Controller

[English](README.en.md) · [从 v1.3.0 升级](docs/upgrade.md) · [下载候选版](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0-rc.2) · [稳定版 v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) · [安装与恢复](docs/install.md)

在中兴 U30 Pro 的圆屏上开关 VPN、切换节点，手机或电脑通过 UFI 网页导入订阅。连接热点或 USB 的设备可以共用网关。规则分流和全局代理分别记住上次手选的节点。

> **已安装官方 v1.3.0？[直接升级到 v2.2.0-rc.2](docs/upgrade.md)，不用先卸载。** 关闭 VPN 后安装，重启并换用新版 UFI 插件。订阅和已选节点会保留，模式沿用全局代理，VPN 保持关闭。
>
> 预发布版仅支持已 root 的 MU5358 / B23 全新安装，或从未改动的官方 v1.3.0 升级。rc.1 和自行部署的版本暂不支持。已做主机模拟，仍待真机验收。[查看测试范围](docs/testing.md)

![U30 Pro 圆屏与网页管理示意](docs/assets/overview.svg)

## 第一次安装

先确认系统显示 **U30ProV1.0.0B23**、Android API 35、arm64-v8a，已安装 Magisk 28.1 或以上和 UFI-TOOLS，系统原本处于 SELinux Permissive。其他固件暂未适配。请先看[完整条件](docs/install.md)和[设备准备](docs/setup.md)。安装包不负责刷机或获取 root。

**下载一个安装包，再下载网页插件。** 两个入口装的是同一份模块。

| 下载 | 用法 |
| --- | --- |
| [本机安装器 APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN-2.2.0-rc.2-Installer.apk) | 在 U30 Pro 上安装并打开，按提示授权 Magisk。适合首次使用 |
| [Magisk ZIP](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN-2.2.0-rc.2-Magisk.zip) | 已熟悉 Magisk 可选这一项，在模块页从本地安装，保持 ZIP 原样 |
| [UFI 网页插件](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt) | 两种入口都需要。保留文件名 `U30ProVPN.txt`，重启后导入 |
| [SHA256SUMS](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/SHA256SUMS) | 对照下载文件的 SHA-256，校验方法见[安装说明](docs/install.md) |

设备不能直接访问 GitHub 时，先将[官方 Mihomo 核心压缩包](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz)原样放进 **U30 Pro 自己的** `/sdcard/Download/`。安装器优先校验该文件。没有文件或系统拒绝读取时才尝试联网下载。安装器不会采用校验失败的文件。[离线准备说明](docs/install.md#mihomo-核心)

1. 核对下载文件，选择上面任一安装入口。看到模块已暂存后重启，首次启动 VPN 默认关闭。
2. 连接 U30 Pro，在可信网络登录 [UFI 管理页](http://192.168.0.1:2333/)，通过「插件功能 → 添加插件(.txt文件) → 提交」导入插件。
3. 进入「订阅」，填入自己的 HTTPS 订阅链接并点「保存并更新」。可用端口为 443 和 8443。包内没有账号、节点或订阅。
4. 选择节点，开启 VPN，看到「运行中」后再用客户端检查联网。圆屏入口在安装器的「打开控制」或 Magisk 模块的「操作」里。

## 日常使用

- 全新安装默认使用**规则分流**。局域网和匹配国内规则的流量会直连。选择**全局代理**后，客户端流量默认经 VPN 组转发。
- 在圆屏「节点」页按住一行左滑，点「测速」只测这一项。底部「测速」测整份列表。数字是延迟，单位为毫秒。没有定时全节点测速。
- 「设备」页可以按需检查出口。重启后要等网关就绪，冷启动阶段无法保证流量已受保护。
- VPN 运行时，原厂 WebUI 部分端口会被阻断。UFI 的 2333 管理入口保留。需要原厂网页时请先确认可以安全关闭 VPN。
- **外接个人 Wi-Fi 为可选实验功能。** 先通过 USB 数据线确认电脑能访问 UFI，再在「外接 Wi-Fi」保存本机原厂管理密码。接入外部网络时设备会关闭自己的热点。基础 VPN 不要求在插件中保存原厂密码。本版不支持 802.1X 企业认证。

![圆屏操作示意](docs/assets/native-ui.svg)

<details>
<summary>查看网页控制面板（模拟数据）</summary>

![UFI 网页管理预览](docs/assets/web-preview.png)

</details>

## 数据与反馈

设备会保存订阅、节点和可选的无线网络信息。原厂密码的认证摘要同样是敏感数据。请勿分享运行目录、备份、二维码、完整日志或未遮挡的截图。准备卸载时，先移除不再需要的外接网络，恢复热点，清除已保存的原厂认证信息，然后关闭 VPN。详见[卸载与恢复](docs/install.md)。

[使用说明](docs/usage.md) · [常见问题](docs/faq.md) · [提交问题](https://github.com/zj-yzj/u30pro-vpn-controller/issues) · [构建](docs/building.md) · [架构](docs/architecture.md) · [适配](docs/device-integration.md) · [贡献](CONTRIBUTING.md)

项目原创代码和文档以 [MIT](LICENSE) 发布。第三方程序和规则数据保留各自许可，详见[第三方声明](THIRD_PARTY_NOTICES.md)。
