# 架构

[English](architecture.en.md) · [返回首页](../README.md)

![U30 Pro 数据与管理路径示意](assets/architecture.svg)

`v2.2.0-rc.2` 的网页面板与圆屏应用共用设备端 Go 管理器，Mihomo 作为独立进程负责代理转发。图示为早期架构，候选版的实机验收进度见[测试记录](testing.md)。

```text
UFI 网页面板 ── 既有 UFI 认证 root 接口 ──┐
                                         ├── webctl ── Unix HTTP socket ── Mihomo
圆屏 Android 应用 ── 本地 socket ── webbridge ┘       └── 网关 control.sh
```

## 管理边界

`webctl` 负责目标开关状态、节点选择、订阅规范化、持久化和操作事务。订阅内容在设备端处理，不提交到公共转换服务。网页与原生请求使用 RSA-OAEP-SHA256/AES-256-GCM 封装；root 私钥在设备运行时生成，源码没有预置私钥。

`webbridge` 限制请求类型，通过内核 peer credentials、Package Manager 信息和 APK 摘要识别应用。圆屏控制应用没有 Internet 权限，也不直接取得 root。包名和 socket 名称是配套协议的一部分；修改时需要同时修改双方与安装信任记录。

## 安装路径

Magisk ZIP 与独立 `com.codex.u30vpn.installer` APK 使用相同模块字节。安装器 APK 经用户 root 授权执行 `magisk --install-module`；它也无 Internet 权限。全新安装时，root 辅助程序优先核验[设备上的官方 GZIP 文件](install.md#mihomo-核心)，文件缺失或访问受限时尝试联网获取。`u30setup` 先验证固定设备/文件/网络对象基线，准备时仅暂存模块，重启后再协调 runtime、APK、trust 和提交。

全新安装时没有订阅或节点，管理密钥在设备生成。[从官方 v1.3.0 升级](upgrade.md)会核验并复用原核心，保留订阅、缓存节点、选中项和设备密钥，选择全局代理。两种情况下 VPN 都处于关闭状态。信任记录仅接受实际 APK 与发行物固定摘要匹配的 UID/路径。未知已有运行目录或同包应用会被拒绝。完整流程、冷启动行为与卸载保留数据见[安装与恢复](install.md)，测试记录见[测试与设备验证](testing.md)。

Mihomo controller 使用设备本地 Unix socket，不为本项目新增 LAN TCP 管理端口。网页依赖 UFI 的现有 root 管理权限；该环境本身的安全性不由请求加密替代。

## 模式和上行

规则分流默认使用 `config-rule.yaml` 和随包分发的三份本地 MRS 规则。全局代理使用 `config-global.yaml`。两种配置共用设备上的订阅，分别保存节点选择。更改上行和更改代理模式是独立操作。

外接 Wi-Fi 使用 `wlan0` 连接个人网络，电脑经 USB 接入。此操作会关闭设备自身热点。只在可信连接下保存本机原厂管理密码，插件在设备留存的认证摘要应按密码保护。无线网络配置单独保存在厂商目录，卸载后仍可能保留。详见[使用说明](usage.md#外接-wi-fi)。

## 测速语义

圆屏“测速”和网页“手动测速”触发整批测量，圆屏左滑可单测。网页“刷新”仅读取当前状态。单节点测速保留当前手动选择。前台界面及可选悬浮入口读取本地状态和可见性；状态读取获取已有结果，不发起外部测量。

按需检测出口、更新订阅和接入外部 Wi-Fi 时的 DNS 检查会产生网络请求。参考配置不设置定时 provider health-check 或 URLTest 自动测速组。

## 网关参考

网关脚本需要匹配设备原厂网络环境，包括桥接口、策略路由、DNS 与 SFP 加速状态。参考源码包含保护和恢复逻辑，具体集成前提见[网关文档](../gateway/README.md)。
