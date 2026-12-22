# 网关参考源码

[English](README.en.md) · [项目首页](../README.md)

`reference/` 是 U30 Pro B23 的 Android 网关源码。它包含控制脚本、Mihomo 监督程序和启动模板。开发和移植前请核对[网关前提](reference/README.md)。

`v2.2.0-rc.2` 预发布版支持全新安装和[从官方 v1.3.0 升级](../docs/upgrade.md)，使用[安装与恢复](../docs/install.md)中的 Magisk ZIP 或 Android 安装器。安装器负责建立私有运行目录、核验配置及[本地或在线获取的核心](../docs/install.md#mihomo-核心)。全新安装生成设备密钥，升级保留已有密钥。不要直接复制模板到设备执行。
