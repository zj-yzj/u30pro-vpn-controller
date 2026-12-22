# Android 网关参考

[English](README.en.md) · [项目首页](../../README.md)

本目录供开发使用。`v2.2.0-rc.2` 预发布版在符合条件的 U30 Pro B23 上支持全新安装和[从官方 v1.3.0 升级](../../docs/upgrade.md)。请按[安装与恢复](../../docs/install.md)选择安装包。不要直接复制模板到设备执行。

## 文件选择

| 文件 | 用途 |
| --- | --- |
| `control.sh` | 固定入口提供 start、stop、status 和 disable，检查监督进程身份和明确停止标记 |
| `vpn-service.sh.in` | 检查核心与两份模式配置的摘要，维护 TUN、路由、防火墙、SFP 和异常重启 |
| `service.sh.in` | 展示在完成安装事务恢复后启动控制桥与管理器的顺序 |

实际发行模块由 `release/module/service.sh` 调用 `u30setup boot`。安装记录、APK 身份和中断恢复逻辑位于 `web-manager/internal/installer/`。

## 摘要参数

[发布构建脚本](../../release/build.ps1)通过 [package.mjs](../../release/package.mjs) 渲染监督程序。每个占位符在模板中恰好出现一次，值为文件原始字节的 SHA-256，用 64 个小写十六进制字符表示。

| 参数 | 对应文件 |
| --- | --- |
| `@@MIHOMO_SHA256@@` | 预先放到设备或安装时在线下载的官方 Mihomo 核心，取解压并核验后的摘要 |
| `@@CONFIG_RULE_SHA256@@` | [config-rule.yaml](../../web-manager/device/config-rule.yaml) |
| `@@CONFIG_GLOBAL_SHA256@@` | [config-global.yaml](../../web-manager/device/config-global.yaml) |

三份 MRS 规则的摘要另见 [release/rules.json](../../release/rules.json)。构建时核验，模块安装到 `cache/rules/`。修改配置或规则时应一起复核文件、清单和摘要。请勿关闭校验。

## 已保留的设备假设

- 型号与固件应满足[安装前确认](../../docs/install.md#安装前确认)。运行根目录为 `/data/adb/u30pro-vpn`，模块目录为 `/data/adb/modules/codex_u30pro_vpn`。
- 局域网为 `br0`、`192.168.0.1/24`，IPv4 转发已开启。SFP 入口为 `/proc/net/sfp/enable`，启动前和正常退出后应为 `1`。
- TUN 名称为 `U30VPN`，VPN 使用表 20131 和优先级 9490、9491。外接 Wi-Fi 使用表 20132 和优先级 9500、9501。保留 `U30VPN` 与 `U30STA` 相关专用链，发现冲突先核实归属。
- 系统需有兼容的 `ip`、`iptables`、`ip6tables`、`stat`、`sha256sum`、`nohup`、`setsid`、`timeout` 等工具。外接个人 Wi-Fi 还依赖 USB 共享、`wlan0`、原厂控制服务、WPA 接口和 DHCP 客户端。本版不提供个人网络例外和系统调优脚本。
- 设备私钥、订阅、认证摘要和本机 APK 信任记录都不随源码分发。全新安装时 VPN 关闭，节点为空。升级保留原有节点。

## 运行保护与测速

`healthy()` 只检查核心进程、TUN、SFP 和路由。故障后监督程序尝试保留阻断规则并重启核心。冷启动存在保护尚未建立的时间，“待检查”也无法确认阻断。

两份模式配置使用文件 provider。`VPN` 和 `Auto` 均为手选组，`GLOBAL` 指向 `VPN`。整批和单节点测速由用户触发。状态刷新不发起测速，外接 Wi-Fi 接入、主动检测出口和订阅更新仍可能联网。

访问原厂 WebUI 前请先关闭 VPN。网关运行时会限制局域网对 80、443、8080、8443 管理端口的访问，UFI 仍使用 2333。卸载前的外接网络与设备认证处理见[使用说明](../../docs/usage.md#外接-wi-fi)。本候选版尚待实机验收，详见[测试记录](../../docs/testing.md)。
