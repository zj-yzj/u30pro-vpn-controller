# U30 Pro VPN Controller

[English](README.en.md) · [从 v1.3.0 升级](docs/upgrade.md) · [下载候选版](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0-rc.2) · [稳定版 v1.3.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) · [安装与恢复](docs/install.md)

在中兴 U30 Pro 的圆屏上开关 VPN、选择节点，手机连热点，电脑插 USB，就能共用这台网关。**2.2 还可以让 U30 Pro 连上现有 Wi-Fi，再通过 USB-C 给电脑上网。**

> **v2.2.0-rc.2 预发布版** · 仅适用于已 root 的 MU5358 / B23。支持全新安装和[从官方 v1.3.0 保留订阅升级](docs/upgrade.md)。升级前先关 VPN，不要卸载。RC1 和自用改版暂不支持。[主机模拟已通过，真机待验。](docs/testing.md)

[第一次安装](#第一次安装) · [外接 Wi-Fi 图解](docs/usage.md#外接-wi-fi) · [节点测速](docs/usage.md#节点选择与手动测速) · [订阅管理](docs/usage.md#订阅管理)

## 三种联网方式

![外接 Wi-Fi 示意图。U30 Pro 连接已有无线网络，关闭自身热点，通过 USB-C 给电脑上网](docs/assets/overview.svg)

| 使用场景 | U30 Pro 从哪里上网 | 手机或电脑怎么连 |
| --- | --- | --- |
| 出门给多台设备共享流量 | 蜂窝网络 | 连随身热点，也可以插 USB |
| 只给一台电脑用 | 蜂窝网络 | 关闭热点，只用 USB |
| 桌边已有 Wi-Fi | 外接个人 Wi-Fi（实验功能） | 关闭热点，只用 USB |

### 让 U30 Pro 连上已有 Wi-Fi

先插好 USB 数据线，确认电脑能**通过 USB 打开 [UFI](http://192.168.0.1:2333/)**。进入外接模式会关闭 U30 Pro 自身热点。在网页「外接 Wi-Fi」里保存原厂管理密码，点「进入外接 Wi-Fi 模式」，扫描、选网并连接。只使用 VPN 可以跳过这一步。暂不支持 802.1X 企业认证。

![UFI 外接 Wi-Fi 预览，扫描结果显示频段、加密方式和信号强度，上方可切回 5G 并选择是否恢复热点](docs/assets/wifi-choices.png)

连上后，网页能看到当前上行、信号强度和入站隔离状态。出门时，在圆屏「设备」点 **5G+热点** 就能恢复随身热点。只想继续给电脑上网，选 **5G纯USB**。[查看分步配网图解](docs/usage.md#外接-wi-fi)

## 在圆屏上操作

![2.2 圆屏示意，依次为主页切换模式、设备页切换上行和左滑节点测速](docs/assets/native-ui.svg)

- **主页**可以切换「规则分流」和「全局代理」，两边各自记住上次手选的节点。规则分流让局域网和命中国内规则的流量直连，全局代理默认通过 VPN 组转发。
- **设备**显示当前上行、USB、电量和温度。想知道所选节点能不能联网，点「检测出口连通」做一次 HTTPS 检查。部分读数取决于固件。
- **节点**里左滑一行，点右侧「测速」只测这一项，当前出口不变。底部「测速」测整份列表。刷新只读取结果，没有定时全节点测速。
- **更多**里可以更新已保存的订阅，或在原厂首页放一个[可拖动的 VPN 快捷按钮](docs/usage.md#首页悬浮快捷入口)。退出控制页后 VPN 继续运行。

## 在 UFI 网页上管理

![UFI 面板预览，显示 USB、外接 Wi-Fi、设备电量与温度、全局代理和出口连通结果](docs/assets/vpn-global.png)

图中 U30 Pro 正通过外接 Wi-Fi 上网，全局代理选中了东京节点。下方的 **204** 表示这次出口连通检查成功。想比较不同节点的延迟，去「节点 → 手动测速」。新增或更换 HTTPS 链接，在「订阅」里操作。

[对照两种路由模式](docs/usage.md#规则分流和全局代理) · [查看节点搜索与测速](docs/assets/vpn-nodes.png) · [查看订阅面板](docs/assets/vpn-subscription.png)

*圆屏为操作示意图，网页截图来自离线预览，网络、节点和读数均为模拟数据。*

## 第一次安装

先确认系统显示 **U30ProV1.0.0B23**、Android API 35、arm64-v8a，已安装 Magisk 28.1 或以上和 UFI-TOOLS，系统原本处于 SELinux Permissive。其他固件暂未适配。请先看[完整条件](docs/install.md)和[设备准备](docs/setup.md)。安装包不负责刷机或获取 root。

**已经安装 RC2？** [只更新 UFI 网页插件](docs/usage.md#使用前确认)即可修正角标，无需重刷模块。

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

## 连接设备前

重启后要等网关就绪，冷启动阶段无法保证流量已受保护。VPN 运行时，原厂 WebUI 部分端口会受限，UFI 的 2333 管理入口保留。[查看网页使用说明](docs/usage.md#ufi-网页面板)

## 数据与反馈

设备会保存订阅、节点和可选的无线网络信息。原厂密码的认证摘要同样是敏感数据。请勿分享运行目录、备份、二维码、完整日志或未遮挡的截图。准备卸载时，先移除不再需要的外接网络，恢复热点，清除已保存的原厂认证信息，然后关闭 VPN。详见[卸载与恢复](docs/install.md)。

[使用说明](docs/usage.md) · [常见问题](docs/faq.md) · [提交问题](https://github.com/zj-yzj/u30pro-vpn-controller/issues) · [构建](docs/building.md) · [架构](docs/architecture.md) · [适配](docs/device-integration.md) · [贡献](CONTRIBUTING.md)

项目原创代码和文档以 [MIT](LICENSE) 发布。第三方程序和规则数据保留各自许可，详见[第三方声明](THIRD_PARTY_NOTICES.md)。
