# 测试记录

[English](testing.en.md) · [项目首页](../README.md) · [构建说明](building.md)

## v2.2.0-rc.1 候选版

**验证止于主机与模拟安装。** 尚未用这份候选包在空白 B23 设备上完成全新安装、重启、真实联网、断电恢复或卸载。以前版本的自用记录仅作参考。

| 检查 | 结果 |
| --- | --- |
| Windows 主机上的 Go 常规与 diagnostic 测试 | 通过。各跳过一项只适用于 POSIX 的文件权限测试 `TestBootstrapRejectsUnsafeProductionFileModes` |
| Go vet 和 Linux/arm64 交叉编译 | 通过 |
| 安装器 | 37 项核心检查及进程超时、输出限制测试通过 |
| 控制应用 | 加密请求、左滑手势和 240 × 240 圆屏几何检查通过 |
| 网页插件 | 15 项逻辑测试与本地 HTTP 预览通过。用模拟数据走通保存和清除认证、外接网络、恢复热点、订阅和模式切换 |
| 安装入口 | 13 项模块、打包与版本测试通过。两份 APK 校验同一签名，安装器内嵌 ZIP 与单独发布的 ZIP 一致 |
| 规则和配置 | 用 Mihomo v1.19.32 将三份公开列表重建为 MRS，逐字节比对。用 Windows 同版核心和临时目录检查双模式，分别使用空节点列表与文档示例节点 |
| 安装模拟 | 读取实际 ZIP，验证 25 条清单记录、9 个运行文件、篡改拒绝。配合固定摘要的官方 Android 核心模拟首次准备、两次开机、初始空配置和卸载，未执行包内程序 |

### 如何复验

按[构建说明](building.md)生成发行包并运行校验。下列命令从仓库根目录运行，两个环境变量均指向已有的绝对文件路径。只设置第一个时检查 ZIP，两个都设置时额外模拟离线安装。

~~~powershell
$env:U30PRO_TEST_MODULE_ZIP = (Resolve-Path "$releaseOut/U30ProVPN-2.2.0-rc.1-Magisk.zip").Path
$env:U30PRO_TEST_OFFLINE_CORE = (Resolve-Path $officialCoreGzip).Path
go -C web-manager test ./internal/installer -run '^TestReleaseModuleZIP$' -count=1 -v
~~~

### 真机验收清单

选择一台满足[设备条件](install.md)且没有旧部署的测试机。确认首次重启后 VPN 关闭、节点为空。导入测试订阅，分别检查 Wi-Fi 与 USB 客户端、两种模式的实际出口、单节点和整组手动测速、重启后设置保留。最后验证退出外接网络、恢复热点、关闭 VPN 和卸载后的原厂联网。报告只需提供版本、现象与脱敏错误码。

## v1.3.0 正式版检查

正式版沿用已在自用设备测试的功能，统一版本标识并递增 Android 版本码。发布前重新运行了以下检查：

| 检查 | 结果 |
| --- | --- |
| Go 普通 / diagnostic 测试 | 233 / 234 个测试事件通过 |
| Go vet | 通过 |
| 网页逻辑 | 12 项通过 |
| 模块、打包与版本一致性 | 12 项通过 |
| 安装器核心检查与子进程测试 | 37 项及输出上限、超时检查通过 |
| 圆屏几何 | 通过 |

Windows 下仍跳过同一项 POSIX 文件权限专项。正式版的构建提交、文件摘要和证书信息见 [v1.3.0 Release](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v1.3.0) 的 `release-manifest.json`、`SHA256SUMS` 和 `APK-CERTIFICATE.txt`。

## v1.3.0-alpha.1 发行检查

以下是这次安装包构建时的记录，源码提交和文件摘要保存在 Release 的 `release-manifest.json` 中。后续文档更新不改变安装包的构建来源。

| 检查 | 结果 |
| --- | --- |
| Go 普通测试 | 233 个测试事件通过 |
| Go diagnostic 测试 | 234 个测试事件通过 |
| Go vet、Linux/arm64 静态构建 | 通过 |
| 网页逻辑 | 12 项通过 |
| 模块与打包 | 10 项通过 |
| 安装器 | 37 项核心检查、子进程输出上限与超时测试通过 |
| 圆屏控制应用 | 加密互操作、手势与圆屏几何检查通过 |
| 发行资产 | APK 签名、ZIP 文件清单与权限、内嵌 ZIP 一致性通过 |

两组 Go 测试均在 Windows 上跳过了一项 POSIX 文件权限专项：`TestBootstrapRejectsUnsafeProductionFileModes`。安装引擎还覆盖了事务中断重入、未知应用拒绝、校验失败、并发请求和延期卸载等模拟场景。

上传后已从 GitHub 重新下载六份资产，核对摘要、模块中的 20 项文件、可执行架构、配置摘要和必要许可证。

测试命令见[构建说明](building.md)。校验下载文件时使用同一 Release 的 `SHA256SUMS`。
