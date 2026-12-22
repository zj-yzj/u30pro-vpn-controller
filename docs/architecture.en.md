# Architecture

[简体中文](architecture.md) · [Project home](../README.en.md)

![U30 Pro data and management paths](assets/architecture.svg)

In `v2.2.0-rc.2` the web panel and round screen share the on-device Go manager. Mihomo handles proxy forwarding in a separate process. The drawing illustrates the earlier architecture. For candidate validation, see [Testing](testing.en.md).

```text
UFI web panel -> existing UFI authenticated root API --+
                                                    +-> webctl -> Unix HTTP socket -> Mihomo
Android app -> local Unix socket -> webbridge --------+          -> control.sh
```

## Management boundary

`webctl` owns desired power state, node selection, subscription normalization,
persistence and operation transactions. Subscription content is processed on
the device; it is not submitted to a public conversion service.
Browser and native requests use RSA-OAEP-SHA256 and AES-256-GCM envelopes.
The root-side key is generated at runtime, rather than shipped in source.

`webbridge` accepts a limited protocol and identifies clients through kernel
peer credentials, Package Manager information and the installed APK digest.
The circular control app has no Internet permission and does not receive direct root
access. Package and socket names form a shared protocol: changing one requires
updating both ends and the installation trust record.

## Installation path

The Magisk ZIP and separate `com.codex.u30vpn.installer` APK use identical module
bytes. The installer APK requests user root consent and invokes
`magisk --install-module`. The APK has no Internet permission. On a fresh installation the root helper first checks the [official gzip on the device](install.en.md#mihomo-core). If missing or inaccessible, it attempts an online download. `u30setup` checks the fixed device,
file manifest and network baseline, stages module files during preparation, then
reconciles runtime, APK, trust and commit after reboot.

Fresh installations create an empty subscription and a device-specific key. [Upgrades from official v1.3.0](upgrade.en.md) verify and reuse the existing core, preserve the subscription, cached nodes, selection and management key, and select Global mode. Both paths leave VPN off.
Trust accepts actual UID/path only when the installed APK matches the fixed
release digest. Unknown runtimes or same-package applications are refused.
See [Installation and recovery](install.en.md) for the full flow, cold-boot behavior,
deferred teardown and retained private backups, and [Testing](testing.en.md) for test coverage.

The Mihomo controller uses a device-local Unix socket. This project does not
add a LAN TCP administration listener. The web panel relies on UFI's existing
root authentication; request encryption does not replace the security of that
environment or of the rooted firmware.

## Routing and uplinks

Rule mode starts from `config-rule.yaml` with three bundled MRS rule sets. Global mode uses `config-global.yaml`. Both read the same on-device subscription and remember independent node selections. Changing the uplink and selecting a routing mode are separate operations.

External mode turns off the hotspot and uses `wlan0` for personal Wi-Fi while the computer connects by USB. Enter the stock admin password only on a trusted connection. Treat its on-device authentication digest like a password. Wi-Fi profiles live separately in vendor storage and can remain after uninstall. See [External Wi-Fi](usage.en.md#external-wi-fi).

## Manual latency measurements

Tap “测速” on the device or “手动测速” on the web for a full test. Web Refresh only reads state. A single-node test does not change the selected exit. Status reads
retrieve existing results and do not initiate measurements.

The foreground interface and optional floating entry read local status and
visibility. Exit checks, subscription updates and DNS checks while joining external Wi-Fi can use the network. The reference configuration has
neither periodic provider health checks nor a URLTest group.

## Gateway reference

Gateway scripts depend on the stock device network layout, including the LAN
bridge, policy routing, DNS and SFP acceleration state. The reference source
includes protection and restoration logic. Read
[gateway integration notes](../gateway/README.en.md) before adapting it.
