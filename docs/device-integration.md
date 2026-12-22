# 设备集成边界

[English](device-integration.en.md) · [返回首页](../README.md)

`v2.2.0-rc.2` 面向已有 Magisk 和 UFI 的 U30 Pro B23，支持全新安装和[从官方 v1.3.0 升级](upgrade.md)。日常安装请看[安装与恢复](install.md)。本候选版尚未完成实机全链路验证。

## 已有运行环境

- 型号与 device 均为 `MU5358`，`arm64-v8a`，API 35，固件 display 为 `U30ProV1.0.0B23`。Magisk 版本码至少 `28100`，SELinux 原本已为 Permissive。安装器保留机型和系统限制。
- `br0` 为 `192.168.0.1/24`，IPv4 转发开启，SFP 基线为 `1`。预检核对 TUN、路由表 20131 与 20132、规则优先级 9490、9491、9500、9501 和网关、外接 Wi-Fi 专用链的占用情况。
- UFI-TOOLS 的认证 root 接口需已可用。VPN 开启后局域网访问原厂 WebUI 端口 80、443、8080、8443 受限，UFI 仍走 2333。
- 外接个人 Wi-Fi 依赖 `wlan0`、设备端 WPA 控制接口、Magisk BusyBox 的 DHCP 客户端和可用的 USB 共享。请先确认 USB 能打开 UFI。USB 链路指示仅反映接口状态。

## 安装阶段与恢复

Magisk ZIP 和 Android 安装器内的 ZIP 字节相同。`u30setup` 检查设备与文件清单。全新安装优先读取[本机官方 Mihomo 压缩包](install.md#mihomo-核心)，缺失或不可访问时尝试在线获取。两种方式均核验压缩包和解压后核心的大小及摘要。重启后，`release/module/service.sh` 调用 `u30setup boot`，在 root 私有目录准备运行文件、初始化、安装圆屏应用并记录信任信息。直接复制参考模板不会执行此流程。

- 根目录为 `/data/adb/u30pro-vpn`。全新安装时 `webctl bootstrap` 创建设备密钥、空 provider 和关闭状态。无节点时开启返回 `not_configured`。
- `config-rule.yaml` 和 `config-global.yaml` 分别对应规则分流和全局代理。三份规则库随模块从 `payload/rules/` 安装到 `cache/rules/`。订阅和管理密钥由各设备独立生成或录入。
- 升级仅限 VPN 已关闭、操作空闲且安装记录、运行文件和控制应用能核验的官方 v1.3.0。安装器复用通过校验的 Mihomo 核心。重启时保留订阅、缓存节点、选中项和设备管理密钥。旧配置的唯一规则是 `MATCH,VPN`，升级后使用全局代理，VPN 保持关闭。
- 旧运行目录留在本机，视为敏感备份。中断后仅能继续可核验的事务，不保证自动回退或 APK 降级。后续开机读取保存状态，冷启动有保护尚未就绪的时间。
- 控制热点前，需要在可信 USB 连接下通过 UFI 保存本机原厂管理密码。`web/zte-web-auth` 只保存认证摘要，权限为 `0600`。摘要可参与原厂登录，须按密码保管。
- 卸载时如检测到外接 Wi-Fi 相关对象，返回 `wifi_sta_active` 并延后清理。先在外接模式移除需要忘记的网络，切回蜂窝并恢复热点，再清除管理密码摘要并关闭 VPN。无线网络配置位于厂商目录，不随模块自动删除。详见[卸载与保留的数据](install.md#卸载与保留的数据)。

## 原生应用信任

安装器的包名为 `com.codex.u30vpn.installer`，圆屏应用为 `com.codex.u30vpn`。安装器按完整包名识别控制端，核对实际 APK 的 SHA-256、UID 独占性和路径，生成本机信任记录。桥接服务在连接时核验本机调用方。不要复用其他设备的 UID、私钥或信任记录。

## 验证范围

主机测试使用模拟控制器和合成数据。请分别核对[网关参考](../gateway/reference/README.md)、[构建与验证](building.md)和[测试记录](testing.md)。本版未纳入个人网络例外、系统调优、802.1X 或 Windows 配套脚本。
