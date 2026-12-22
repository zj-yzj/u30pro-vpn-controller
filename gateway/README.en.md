# Gateway reference source

[简体中文](README.md) · [Project home](../README.en.md)

`reference/` contains the controller scripts, Mihomo supervisor and boot template for U30 Pro B23. Read the [gateway assumptions](reference/README.en.md) before adapting them.

The `v2.2.0-rc.2` prerelease supports fresh installs and [upgrades from official v1.3.0](../docs/upgrade.en.md). Use the Magisk ZIP or Android installer described in [Installation and recovery](../docs/install.en.md). The installer creates a private runtime and checks both the configurations and [Mihomo core](../docs/install.en.md#mihomo-core). Fresh installations create a device key. Upgrades reuse the verified existing core and retain the device key. Do not copy the templates directly to a device.
