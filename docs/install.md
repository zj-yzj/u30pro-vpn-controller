# 安装与恢复

[English](install.en.md) · [设备准备](setup.md) · [项目首页](../README.md) · [使用说明](usage.md) · [常见问题](faq.md)

**`v2.2.0` 支持已 root 的 U30 Pro B23 全新安装，也可从未改动的官方 v1.3.0 升级。** 已装 v1.3.0 请直接看[保留订阅升级指南](upgrade.md)，不要先卸载。其他版本、修改版和手工部署请保留现状。

**已安装 RC1 或 RC2？** 保留现有模块和同版插件，不要覆盖安装 v2.2.0。已装 RC2 的用户如需重新导入，请用 [RC2 专用插件](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt)。

本版尚未完成实机全新安装、升级、联网和卸载验收。早期自用版本的验证只作历史参考，详见[测试记录](testing.md)。本安装器不获取 root，也不刷写固件。

设备还没有 root，或者尚未安装 UFI？先看[从设备准备到 VPN 可用](setup.md)，其中有 B23 root 记录和 UFI 准备步骤。

## 安装前确认

请逐项核对。安装器遇到不匹配或未知状态会拒绝继续，不要修改属性、关闭 SELinux 或删除已有数据来绕过检查。

| 项目 | 本版要求 |
| --- | --- |
| 设备与型号属性 | U30 Pro；device/model 均为 `MU5358` |
| 系统与架构 | 原厂 Android，API **35**，`arm64-v8a` |
| 固件 display | 精确为 `U30ProV1.0.0B23` |
| root 管理 | 已安装并正常工作的 **Magisk 28.1 或更新版本**，版本码至少 `28100` |
| SELinux | 系统本来就为 `Permissive`；安装器不修改 SELinux 级别 |
| 热点网络 | `br0`，`192.168.0.1/24`，IPv4 forwarding 已开启，SFP 基线为 `1` |
| 首次部署 | 没有 `/data/adb/u30pro-vpn`、同包控制应用或冲突的专用网络对象；`/data/adb/modules/codex_u30pro_vpn` 与 `/data/adb/modules_update/codex_u30pro_vpn` 均不存在 |
| 原版升级 | [从官方 v1.3.0 升级](upgrade.md)时保留旧模块、控制应用和数据。关掉 VPN，等操作结束，不要有待重启的模块 |
| 订阅录入 | 已安装 UFI-TOOLS，能够登录并使用其认证 root 接口 |
| 核心与空间 | 升级复用校验通过的旧核心。全新安装时 U30 Pro 需能读取[预先下载的核心](#mihomo-核心)，或能访问官方 GitHub 发布资源。需通过安装器空间检查 |

其他固件、KernelSU、APatch、其他热点和 OpenWrt 暂不支持。APK 的 `minSdk 26` 是编译声明，不扩大上表范围。安装前请保留现有可用网络和设备恢复入口。

Magisk 版本码是最低检查值，不是升级建议。若使用[本文记录的 B23 root 套件](root-b23.md)，其说明指定配套 `28103`，应先完成对应的环境修复和重启检查。

**手动安装 ZIP 前，确认 Magisk 没有同 ID `codex_u30pro_vpn` 的待重启模块。** Magisk 可能在检查前替换同 ID 的 `modules_update` 暂存内容。全新安装还要求没有同 ID 的已安装模块。只用一个安装入口，现有目录归属不明时请停止。

## 下载哪些文件

从 [v2.2.0 正式版页面](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0) 的 Assets 下载同一版本的附件。

| 文件 | 用途 |
| --- | --- |
| [`U30ProVPN-2.2.0-Magisk.zip`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Magisk.zip) | 用 Magisk 安装模块 |
| [`U30ProVPN-2.2.0-Installer.apk`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN-2.2.0-Installer.apk) | 可选的 U30 Pro 本机安装入口，内嵌同一个 ZIP |
| [`U30ProVPN.txt`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/U30ProVPN.txt) | 两种入口都需要的 UFI 插件。升级后停用旧插件，换用这份文件 |
| [`SHA256SUMS`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/SHA256SUMS) | 下载文件的 SHA-256 校验清单 |
| [`APK-CERTIFICATE.txt`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/APK-CERTIFICATE.txt) | APK 签名信息与证书指纹 |
| [`release-manifest.json`](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0/release-manifest.json) | 版本、文件身份与构建来源 |

切勿把 ZIP 解压后直接复制到设备运行目录。

下载一个安装包、网页插件和 `SHA256SUMS`。在 PowerShell 中分别运行 `Get-FileHash -Algorithm SHA256 -LiteralPath "下载文件路径"`，核对两份文件。GitHub 自动生成的 Source code 压缩包只提供源码。

<a id="核心通过网络下载"></a>

## Mihomo 核心

两个安装包都不内嵌 Mihomo。[从 v1.3.0 升级](upgrade.md)时会校验并复用原有核心。以下是全新安装的准备步骤。

安装器优先读取 U30 Pro 本机的固定版本文件。**离线准备仅覆盖核心安装**，后续下载订阅和使用节点仍需要网络。

| 场景 | 在安装模块前完成 |
| --- | --- |
| 希望离线安装或设备无法访问 GitHub | 从 [Mihomo 官方下载原始 GZIP 文件](https://github.com/MetaCubeX/mihomo/releases/download/v1.19.32/mihomo-android-arm64-v8-v1.19.32.gz)，核对下方摘要。保留文件名和压缩格式，复制到 U30 Pro 的 `/sdcard/Download/mihomo-android-arm64-v8-v1.19.32.gz` |
| 直接联网安装 | 确认 U30 Pro 能访问 [Mihomo 官方 v1.19.32 发布资源](https://github.com/MetaCubeX/mihomo/releases/tag/v1.19.32) 和 IPv4 DNS `223.5.5.5:53`。设备会下载约 **21.9 MB** 的文件 |

如果文件不存在或系统限制读取，安装器会尝试联网下载。**可读文件校验失败时会停止安装**（`offline_core_invalid`）。请先核对设备上的文件名、文件大小和 SHA-256，再从官方重新获取正确文件。请勿跳过校验。

<details>
<summary>核心文件的校验值</summary>

| 内容 | 字节数 | SHA-256 |
| --- | ---: | --- |
| gzip 下载 | `21866463` | `42b1f2be8702484d3ae6238daab392622f54bd0d264966700f1f28f52596e326` |
| 解压后的核心，约 64.0 MB | `64045272` | `bb9afbd48717f92d59e07da35fb694b83d40d6edb63eb9033c2ee4174137d195` |

</details>

## 方式一：使用 Magisk ZIP

下列两种流程适用于全新安装。升级用户请按[升级步骤](upgrade.md)核对原有节点，无需重新录入订阅。

1. 把模块 ZIP 传到 **U30 Pro 本机**，按上节准备好核心来源。
2. 在 Magisk 的“模块”中选择从本地存储安装，选中 `U30ProVPN-2.2.0-Magisk.zip`。
3. 等待核心校验，确认 Magisk 显示模块已暂存后重启。这一步只暂存模块，不开启 VPN，也不改动热点路由或安装控制 APK。
4. 重启并等初始化完成，在 Magisk 模块卡片点“操作 / Action”，打开“VPN 控制”。首次应显示 **VPN 已关闭、无节点、未保存订阅**。
5. 按下文导入 UFI 插件并录入订阅。

## 方式二：使用 Android 安装器 APK

安装器要装在 **U30 Pro 上**。它的包名为 `com.codex.u30vpn.installer`；日常圆屏控制应用为 `com.codex.u30vpn`。

1. 通过已有的设备管理方式安装 `U30ProVPN-2.2.0-Installer.apk`，打开“U30 Pro VPN 安装”。如需安装来源权限，按系统提示授权。
2. 点“安装 / 升级”，在 Magisk 提示中允许本次 root 授权。
3. 等待“模块已暂存”，再点“现在重启”，或稍后自行重启。应用不会自动重启。
4. 重启后打开安装器，点“打开控制”，也可使用 Magisk 模块 Action。首次应为 VPN 关闭、未配置订阅，然后继续下文。

安装器超时、被关闭或显示“状态未知”时，先查看 Magisk 是否已暂存模块，再决定下一步；超时后 Magisk 可能仍在工作，不要连续点击或反复重装。

<details>
<summary>通过电脑 ADB 安装 APK</summary>

确认连接目标是 U30 Pro 后，在下载目录执行；有多个连接时先选择正确的设备：

```sh
adb install "U30ProVPN-2.2.0-Installer.apk"
adb shell am start --user 0 -n com.codex.u30vpn.installer/.MainActivity
```

ADB 用于安装和打开 APK，模块安装仍需设备已有 Magisk 和本次 root 授权。安装器通过 `magisk --install-module` 安装内嵌 ZIP。核心由 root 辅助程序从设备共享存储或官方资源获取。

</details>

## 首次录入订阅并开启

1. 使用可信设备连接 U30 Pro，打开 [UFI 网页](http://192.168.0.1:2333/)，登录并确认高级功能可用。
2. 进入“插件功能 → 添加插件(.txt文件) → 提交”，导入 Release 中的 `U30ProVPN.txt`。
3. 在“订阅”页填入自己的 HTTPS 链接（端口 443 或 8443），点“保存并更新”，等节点出现。**VPN 仍保持关闭，默认模式为规则分流。**
4. 在网页或圆屏选择节点，点“开启 VPN”。等待实际状态为运行中，再从客户端检查出口、DNS 与 HTTPS。切换到全局代理后可单独记住另一节点。
5. 需要延迟数据时，点圆屏“节点 → 测速”或网页“手动测速”。在圆屏左滑普通节点再点“测速”只测该节点。网页右上角的“刷新”只读取已有结果。

第一次录入及更换链接请用 UFI，圆屏可更新已保存链接。VPN 运行时原厂 WebUI 的 80、443、8080、8443 端口限制局域网访问，UFI 保留 2333。

基础 VPN 操作无需在插件内保存原厂密码。**控制热点或外接 Wi-Fi 前**，请先在可信 USB 连接下确认 UFI 可用，再在“外接 Wi-Fi”保存本机原厂管理密码。详见[操作和认证信息说明](usage.md#外接-wi-fi)。

## 圆屏快捷入口

除了 Magisk Action 和安装器，“更多 → 快捷入口”还能启用悬浮按钮，需在系统设置中授权显示在其他应用上层。权限页不可用或原厂首页未识别时，继续使用前两个入口即可。

退出应用或关闭快捷入口不会关闭 VPN。要停止代理，请在控制页点“关闭 VPN”，等待实际状态并确认原厂联网恢复。

## 重启、重复安装与恢复

- 全新安装后首次启动会生成本机管理密钥，创建空 provider 和节点列表，VPN 关闭。
- 后续重启读取已保存的 VPN 开关状态。上次为开启时，需等 Android 和网关就绪；这段冷启动时间不保证所有客户端流量受隧道或阻断保护，有此要求时请等 VPN 运行后再接入客户端。
- [从 v1.3.0 升级](upgrade.md)会保留原订阅、缓存节点、选中项和管理密钥，选择全局代理，保持 VPN 关闭。升级重启中断时可再重启一次，不保证自动回退或降级 APK。
- 同一版本的首装中断后，启动流程只继续可核验的原安装事务，保留已有密钥和已提交配置。不要复制其他设备的信任记录。
- 已有运行目录、已安装或待重启的同 ID 模块、已有同包控制应用都可能阻止首装。请勿删除旧安装来强行通过检查。
- Magisk 禁用模块影响后续启动。禁用前先退出外接 Wi-Fi、恢复热点并关闭 VPN。卸载请按下面的顺序操作。

## 卸载与保留的数据

1. 若曾使用外接 Wi-Fi，请保留可信 USB 连接。在 UFI 插件“外接 Wi-Fi”中，外接模式下可见已保存网络。对不再需要的网络逐个点“移除”，刷新确认。卸载不会自动删除设备保存的无线网络。
2. 若仍在外接或纯 USB 模式，点“切回 5G + 恢复热点”，确认外接已退出、热点已开启。若之前保存过原厂管理密码，再点“清除已保存信息”。此操作只删除插件的认证摘要，不更改原厂密码。
3. 关闭 VPN，确认客户端恢复原厂联网。最后在 Magisk 中移除模块并按提示重启。控制 APK 必须与本版的安装身份匹配。

从 v1.3.0 升级的设备还会保留[升级前的原运行目录](upgrade.md)。安装器会保留 root 私有备份，其中可能含订阅、节点凭据、密钥、状态和未清除的认证摘要。请勿公开。单独移除安装器或控制 APK 无法卸载模块，UFI 插件可在 UFI 中另行移除。

**清理延后（cleanup deferred）** 时，请保留运行目录 `/data/adb/u30pro-vpn`、安装记录、私有备份和恢复入口。`wifi_sta_active` 表示检测到外接网络相关对象，先检查是否已切回蜂窝及是否有其他组件占用。仍在外接时请先退出。启动早期也可能要等 Android 包管理或网络服务就绪。若 Magisk 已删除模块目录，见下文的人工恢复说明。

## 常见安装问题

| 现象 | 处理方法 |
| --- | --- |
| 型号、固件、API、Magisk 或 SELinux 不匹配 | 停止安装，核对[安装前确认](#安装前确认) |
| 发现已有目录、模块、同包应用或网络对象 | 保留现状，检查归属；不要删数据让检查通过 |
| 核心准备、TLS、摘要或空间检查失败 | 先核对本机 GZIP 文件名、大小和摘要。联网获取时检查原厂联网、`223.5.5.5:53`、系统时间和空间 |
| root 被拒绝或找不到 Magisk | 检查 U30 Pro 本机的 Magisk 和本次授权 |
| 安装器结果未知或超时 | 先看 Magisk 是否已暂存模块，避免重复安装 |
| 重启后没有控制应用或“本机服务未连接” | 等待初始化，检查模块是否启用；持续失败时提供脱敏错误类别 |
| “请先添加有效订阅，再开启 VPN” | 导入 UFI 插件，保存订阅，等节点出现后再开启 |
| 网页没有 VPN 插件 | 手动导入 `U30ProVPN.txt`，确认 UFI 已登录且 root 接口可用 |
| 卸载清理延后或联网异常 | 保留私有数据，检查 VPN、模块和网络管理状态；不要全局清空规则 |

其他问题见 [FAQ](faq.md)，反馈方式见[使用说明](usage.md#故障反馈与部署验收)。

## 模块已删除但清理延期时的人工恢复

<details>
<summary>供熟悉 root 和文件清单的维护者使用</summary>

Magisk 可能在清理未完成时仍删除模块目录，此时无法自动补完。可恢复**同一版本的清理工具**：

1. 保留 `/data/adb/u30pro-vpn`、安装 journal 和所有私有备份，确认 Android、PackageManager 与网络管理已就绪。
2. 取得同版本 Magisk ZIP 并核对 Release 的 SHA-256。已安装和待安装的同 ID 模块目录必须都不存在；若存在，先检查归属。
3. 在可信 root shell 新建 `/data/adb/modules/codex_u30pro_vpn`，立即创建其中的 `disable` 标记，再恢复已核验 ZIP 的原始文件。不要执行 `customize.sh` 或 `magisk --install-module`；清理无需再次下载核心。
4. 设置 root:root 所有权、目录 `0700`，文件按 `manifest.json` 的 `mode` 设置：数据 `0600`，列明的脚本与程序 `0700`。拒绝符号链接和额外 hook，保留 `disable` 标记。
5. 在同一 root shell 执行：

   ```sh
   /data/adb/modules/codex_u30pro_vpn/u30setup uninstall --module /data/adb/modules/codex_u30pro_vpn
   ```

6. 确认输出 `ok: true`、`complete: true` 和备份路径，检查客户端原厂联网，再在 Magisk 中完成移除与重启。若仍延期或归属错误，保留现状继续排查，不全局清空规则或删除私有目录。

此流程只恢复本版清理入口，不适用于其他版本、未知部署或无法启动的设备。

</details>

## 开发者与许可

源码构建与签名见[构建说明](building.md)，网关接入见[设备集成](device-integration.md)。原创代码和文档采用 [MIT](../LICENSE)，上游组件许可见[第三方说明](../THIRD_PARTY_NOTICES.md)。
