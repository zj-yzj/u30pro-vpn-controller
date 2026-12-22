# Frequently asked questions

[中文](faq.md) · [English](faq.en.md) · [Home](../README.en.md) · [Usage](usage.en.md)

These answers cover the **v2.2.0**. Review the [installation requirements](install.en.md#before-installation). Hardware acceptance is pending. See [Testing](testing.en.md).

## Where can I download the stable release?

Open [v2.2.0](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0) and expand **Assets**. Choose the installer APK or Magisk ZIP and download the matching `U30ProVPN.txt` and `SHA256SUMS`. [Latest](https://github.com/zj-yzj/u30pro-vpn-controller/releases/latest) follows the latest stable release. For an older version, use its own release page.

**Already on RC1 or RC2?** Keep your module and its matching plugin. Do not install v2.2.0 over either build. If you need to reimport the plugin on RC2, use the [RC2 plugin](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt).

## Do I need to uninstall v1.3.0 or enter my subscription again?

No. On unmodified official v1.3.0, turn VPN off and wait for operations to finish. Install the update, reboot and replace the UFI plugin. Check your saved subscription, nodes and Global mode before enabling VPN. See the [upgrade guide](upgrade.en.md). Upgrades from RC1, RC2 or private builds are unsupported.

## 1. Can I use it immediately after downloading source, building an APK or importing the plugin?

Choose the Magisk ZIP or installer APK from the [v2.2.0 release](https://github.com/zj-yzj/u30pro-vpn-controller/releases/tag/v2.2.0) and follow [Installation and recovery](install.en.md). Both install the same module on the U30 Pro. Import `U30ProVPN.txt` to add the interface to UFI.

For a fresh installation, the installer checks the [preloaded official core](install.en.md#mihomo-core) first and downloads online if the file is missing or read access is restricted. An invalid local checksum stops installation. After reboot, enter your own subscription through UFI and enable VPN. To explore the interface without a device, use the [offline preview](usage.en.md#preview-on-a-computer).

If UFI is missing, download the [complete installation materials](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/ufi-tools-archive-20261019/U30Pro-UFI-Tools-Archive-20261019.zip) or [standalone 4.1.2 APK](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/ufi-tools-archive-20261019/UFI-TOOLS_WEB_V4.1.2_20260819_1854.apk), then choose the Windows installer or manual ADB in the [preparation guide](setup.en.md#3-install-ufi-and-check-its-advanced-features). Skip installation if UFI already works.

## 2. Does it support other U30 Pro firmware, hotspots or OpenWrt?

This release supports the [fixed device profile](install.en.md#before-installation). Other firmware, root implementations, hotspots and OpenWrt need their own integration. The APK's `minSdk 26` is not the installer's supported Android range. See [Device integration](device-integration.en.md) for the network layout and porting requirements.

## 3. What if the local service is disconnected, trust fails or controls are disabled?

After reboot, allow startup to finish and check that the Magisk module is enabled. Controls are also temporarily disabled during an operation or while fresh status is unavailable.

For a persistent connection failure, check that `webbridge` is running and the backend is initialized. A trust failure needs a check of the installed package, UID, APK path and SHA-256 record, plus private-directory ownership and permissions. Rebuilding changes the APK digest; changing its signer also affects Android updates. Preserve the checks and report the error category instead of loosening permissions or exposing a TCP management port.

## 4. Does exiting the app, closing the page or disabling the shortcut stop VPN?

No. Use **Disable VPN** on Home or the web panel, wait for the running state to update, then check stock connectivity from a hotspot client.

The VPN setting and node choice are saved for later boots. When enabled, VPN starts after Android and the gateway are ready, leaving a cold-start window. Wait for the running state before starting tasks that need the VPN.

## 5. How do I test a node or the full list?

Hold an ordinary node row and swipe left, then tap **Test** (“测速”). Swipe right to close it. This also works on the selected node, while `Auto` has no individual Test button. A single-node test leaves the selection unchanged.

Tap “测速” at the bottom of the round-screen Nodes page or “手动测速” in the web panel to test all nodes. The top-right web Refresh reads existing state. VPN must already be running. See [Node selection and manual measurements](usage.en.md#node-selection-and-manual-measurements).

## 6. Are nodes tested automatically? How does Auto work, and what do missing/failed results mean?

The device does not schedule node scans. A complete manual round can update `Auto` while preserving a manual selection. Joining external Wi-Fi checks DNS, and subscription updates can also make network requests.

Results are latency in milliseconds to `https://www.gstatic.com/generate_204`, expecting HTTP 204. Missing means unmeasured; failed means that check did not pass. A failed check can be specific to the target or current network. Results are not bandwidth measurements, and refreshing status does not renew them.

## 7. Which subscriptions work? Why can my browser open a URL while device updates fail?

Supported input is Clash/Mihomo-style inline `proxies` or a list of node mappings. Other client formats and remote-provider configurations may need conversion first; Mihomo must also support the supplied protocols and fields.

Use HTTPS on port 443 or 8443 with valid TLS and a reachable public IPv4 source. Omit URL user information and fragments. The device may use a different DNS or certificate store. With VPN enabled, Rule mode can retry directly after a failed proxy download. Global mode does not retry directly.

Add or change the URL in UFI's Subscription tab. The round screen updates the saved URL. Keep URLs private because they may contain credentials.

## 8. Will an update failure lose nodes or stop VPN?

Download, parse and validation failures keep the previous configuration. If applying the configuration fails, the manager attempts to restore it. For an incomplete-recovery error, refresh and check the actual running state and exit before continuing.

If a selected node disappears from a successful update, selection falls back to `Auto` with a notice. Updating while VPN is enabled also checks the current exit's HTTPS connectivity once; this does not enable periodic tests.

## 9. Why is the shortcut missing? Are system permission and a notification required?

Open **More → Shortcut**, allow display over other apps in system settings and enable the shortcut. Return to unlocked stock Home and allow time for status to update. It hides in the controller, on other pages, on the lock screen and with the display off.

The shortcut uses an Android foreground service and notification. If permission is allowed but it still does not appear, Home detection, firmware restrictions or the local service may need checking. You can use Magisk's Action or the installer's Open control button meanwhile. See [Home overlay shortcut](usage.en.md#home-overlay-shortcut).

## 10. Why does UFI login trigger a screen-lock prompt? Does the native app need it?

UFI and stock WebUI login can trigger the original screen lock. Close unused pages and unlock normally on the device. With VPN running, the gateway restricts LAN access to stock WebUI ports 80, 443, 8080 and 8443. Use [UFI on port 2333](http://192.168.0.1:2333/) over a trusted connection.

The round screen uses the local bridge. Basic VPN controls do not need a stock password saved in the plugin. For hotspot and external Wi-Fi controls, the backend authenticates with the stock management service using a stored digest. Treat that digest as a secret.

## 11. What tools are required, and why can't an unsigned or newly rebuilt APK be used directly?

See [Building](building.en.md) for toolchain versions and commands. Web builds use Node.js/npm, backend builds use Go, and Android builds use PowerShell, JDK and Android platform/build tools. Full interoperability tests also need `java` and `javac`.

The native build defaults to an unsigned APK. Installation needs signing; updating an existing package normally needs the same certificate. The local bridge separately pins the exact APK digest, which changes when you rebuild. See the [Native guide](../native-manager/README.md) for signing and trust setup.

## 12. How should I report or redistribute safely? Does MIT cover the core and all dependencies?

[Report a problem](https://github.com/zj-yzj/u30pro-vpn-controller/issues) with the model, firmware, version, steps and error category. Review logs and screenshots before sharing: remove subscription URLs, credentials, keys, providers, state, trust and backups.

Original code and documentation use [MIT](../LICENSE). Mihomo, UFI-TOOLS, Magisk, Android and other dependencies retain their upstream licenses. The separate B23 root and UFI material archives are not given a blanket license under this project's MIT terms. UFI-TOOLS itself is published by Minikano / kanoqwq under MIT; other bundled components retain their own licenses. See [Third-party notices](../THIRD_PARTY_NOTICES.md) before redistribution.

## 13. Why is external Wi-Fi disabled?

Use a USB data cable, verify that UFI opens over USB and save this device’s stock admin password under “外接 Wi-Fi”. Verification happens during hotspot control. Save it again if the stock password changes. Switching to external mode turns off the hotspot. Use the web panel to scan and join a personal network. This release does not support 802.1X. See [External Wi-Fi](usage.en.md#external-wi-fi).

## 14. How do I remove saved networks and the authentication digest?

Keep USB connected. Tap “移除” in the saved network list while in external mode. Return to cellular with the hotspot restored, tap “清除已保存信息” to clear the stock authentication digest, then switch VPN off. Uninstall does not erase Wi-Fi profiles automatically. For `wifi_sta_active`, check for external mode or a conflict with reserved network objects. See [Uninstalling and retained data](install.en.md#uninstalling-and-retained-data).
