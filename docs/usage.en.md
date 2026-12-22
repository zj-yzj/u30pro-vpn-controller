# Usage

[中文](usage.md) · [Home](../README.en.md) · [Installation and recovery](install.en.md) · [FAQ](faq.en.md)

**v2.2.0-rc.2 is a prerelease.** Fresh installations start with VPN off and no subscription or nodes. After [upgrading from official v1.3.0](upgrade.en.md), replace the old plugin, check your saved subscription, node selection and Global mode, then enable VPN manually. Hardware acceptance is pending. See [Testing](testing.en.md). The controls are in Chinese.

## Before using a device

[Wi-Fi setup](#external-wi-fi) · [Routing examples](#rule-and-global-modes) · [Latency tests](#node-selection-and-manual-measurements) · [Subscriptions](#subscriptions)

The round-screen drawings are illustrations. UFI screenshots use the plugin's offline preview with fictional data. Verify the file against the [RC2 checksums](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/SHA256SUMS).

**Already running the RC2 module?** For the corrected header, disable the old UFI plugin, import the updated [U30ProVPN.txt](https://github.com/zj-yzj/u30pro-vpn-controller/releases/download/v2.2.0-rc.2/U30ProVPN.txt) and reload the page. The badge shows the plugin version, **v2.2 RC2**. Leave the installed module and APK in place. This does not change the bridge binary or the subscription on your device.

1. On a trusted connection to the U30 Pro, sign in to [UFI](http://192.168.0.1:2333/). Use “插件功能 → 添加插件(.txt文件) → 提交” (Plugins → Add .txt plugin → Submit) to import `U30ProVPN.txt` from the same release.
2. On a fresh installation, open “订阅” (Subscription), enter your own HTTPS URL, tap “保存并更新” (Save and update) and wait for nodes to appear.
3. Select a node and tap “开启 VPN” (Enable VPN). Fresh installations default to Rule mode. Wait for the running state before checking connectivity on a hotspot or USB client.

Basic VPN controls work without saving a stock admin password in the plugin. UFI itself may request that password during login. See [External Wi-Fi](#external-wi-fi) before controlling the hotspot or changing the uplink.

## Native Home and exiting

Open “VPN 控制” with the Magisk module’s **Action** or the installer’s “打开控制” (Open control). Home shows the VPN switch, routing mode, current exit and buttons for Nodes, Device and More.

- “设备” (Device) shows battery, temperatures and uplink information where available. It also offers an on-demand exit check.
- “更多” (More) lets you update a saved subscription, configure the Home shortcut, refresh status or exit.
- **Exiting leaves VPN running.** To stop it, tap “关闭 VPN” (Disable VPN) and confirm the actual state and client connectivity.

![2.2 round-screen illustrations of Home, Device and node testing](assets/native-ui.svg)

## Rule and Global modes

| Mode | Client routing |
| --- | --- |
| 规则分流 (Rule, default for fresh installs) | Local networks and destinations matching the included China domain and IP rules may connect directly. Other traffic follows the selected node. |
| 全局代理 (Global) | Client traffic defaults to the VPN group. The web option to close existing direct connections is checked by default when switching to Global. |

Each mode remembers your manual choice. On the first switch, the controller keeps the current node if available, otherwise it uses `Auto`. Switching modes can interrupt existing connections. With VPN off, the setting applies on the next start.

“运行中” (Running) reflects local runtime checks. For an exit check, tap “检测出口” on the web or “设备 → 检测出口连通” on the round screen. Check the required service from a client as well. “待检查” means protection is unconfirmed. Cold boots have a window before the gateway is ready. Keep clients that need protection disconnected until VPN reports running.

### Two modes, two saved nodes

The examples below pair Rule with Hong Kong and Global with Tokyo. Set the node once in each mode. Switching back recalls that mode’s selection as long as the node is still available. The uplink and VPN mode are separate choices. Changing one does not require you to change the other.

| Rule · Hong Kong | Global · Tokyo |
| --- | --- |
| [![Rule mode, Hong Kong selected, cellular uplink](assets/vpn-rule.png)](assets/vpn-rule.png) | [![Global mode, Tokyo selected, external Wi-Fi and an HTTP 204 result](assets/vpn-global.png)](assets/vpn-global.png) |

Tap either image to enlarge it. The green **204** means the exit check reached its test endpoint. It does not measure throughput or show a public IP address.

## Node selection and manual measurements

| Action | Result |
| --- | --- |
| Tap a regular node | Selects it and applies it immediately if VPN is running |
| Hold a regular row on the round screen, swipe left and tap “测速” (Test) | Tests just that node, leaving your exit unchanged. Swipe right to close. |
| Tap “节点 → 测速” on the device or “手动测速” on the web | Tests the subscription list and shows results automatically |
| Tap web “刷新” (Refresh) or “更多 → 刷新状态” on the device | Reads existing results without testing nodes |

In the web panel, search for a node by name. The blue row marks the current choice. Tap **手动测速** to test the list. The values in ms are latency samples.

![UFI node search, selected node and latency results](assets/vpn-nodes.png)

## Measurements, Auto and status reads

Node tests require VPN to be running. After a complete manual round, `Auto` picks from the successful results. This can change your current exit if you use `Auto`. Manual selections remain in place. `Auto` has no individual Test button.

Results are latency in milliseconds to `https://www.gstatic.com/generate_204`, expecting HTTP 204. “未测速” means there is no result yet. A failure describes that particular check. The device does not schedule periodic node scans. The foreground app and Home shortcut read local state. Normal traffic, DNS checks when joining a network, subscription updates and manual checks still use the network.

## Subscriptions

- **Add or replace a URL.** In UFI, open “订阅” and tap “保存并更新”. Use HTTPS on port 443 or 8443 with valid TLS. Omit URL user information and fragments.
- **Update a saved URL.** Tap “更新已保存的订阅” on the web or “更多 → 订阅 → 更新已保存订阅” on the device. Use Clash/Mihomo inline `proxies` or a list of node mappings. Remote-provider configurations need a compatible inline export.
- **Download path.** VPN off uses a direct download. VPN on tries the local proxy first. Rule mode may retry directly if it fails. Global mode does not retry directly while VPN is enabled.
- **Result.** If the selected node disappears, the manager returns to `Auto`. Updates with VPN enabled also check exit HTTPS connectivity. Download, parsing and validation failures retain the previous configuration. Apply failures trigger a recovery attempt. If recovery remains incomplete, check the actual mode and exit before continuing.

![UFI subscription source, last update and available nodes. The URL field is empty.](assets/vpn-subscription.png)

## External Wi-Fi

**External Wi-Fi is experimental.** The U30 Pro joins a personal Wi-Fi network and shares it with a computer over USB. **Its own hotspot turns off.** You can skip this setup if you only use cellular data and VPN.

![Network diagram showing external Wi-Fi to USB sharing](assets/overview.svg)

### 1. Keep USB access open

Connect a trusted computer with a data cable and make sure you can open [UFI](http://192.168.0.1:2333/) over USB. Keep the cable connected. Under **外接 Wi-Fi**, enter the U30 Pro’s **stock WebUI admin password** and tap **保存管理密码**. The UFI passphrase and Wi-Fi network password are separate. The device stores an authentication digest and checks the password when you use a control. Protect that digest like a password. Save it again if the stock password changes.

![Stock login saved while the cellular hotspot is still active. Enter external Wi-Fi mode is available.](assets/wifi-start.png)

### 2. Scan, choose a network and connect

Tap **进入外接 Wi-Fi 模式** and **扫描附近 Wi-Fi**. Select a network or type its SSID. Confirm the security type, enter its password if required and tap **连接此外部 Wi-Fi**. In this example, Studio-5G is a WPA2 network. The list shows the Wi-Fi band, security and signal level in dBm.

![Selecting Studio-5G, entering credentials and managing saved networks in the offline preview](assets/wifi-scan.png)

WPA2, WPA3-SAE, open and OWE support depends on the access point and device. **802.1X enterprise networks are unsupported.** Choose a network outside `192.168.0.0/24` to avoid a subnet conflict. The form and the saved list can show the same network after connection.

### 3. Check the active uplink

Look for **外接 Wi-Fi** in the first row. The next two rows show association details and inbound isolation status. Confirm connectivity from the USB client. If the external network fails, check the actual route before resuming traffic to avoid unexpected cellular use.

![External Wi-Fi active, example SSID and address, signal at -51 dBm and inbound filtering enabled](assets/wifi-connected.png)

### 4. Switch back to cellular

Use **设备** on the round screen or **外接 Wi-Fi** in UFI. Switching can interrupt sessions. Keep USB connected until you can reach UFI through the restored hotspot.

| Share the hotspot again | Keep USB only |
| --- | --- |
| **5G+热点** on the device or **切回 5G + 恢复热点** in UFI | **5G纯USB** on the device or **切回 5G（纯 USB）** in UFI |
| [![Cellular with the hotspot enabled](assets/wifi-hotspot.png)](assets/wifi-hotspot.png) | [![Cellular with the hotspot off](assets/wifi-usb.png)](assets/wifi-usb.png) |

**Before removal or handoff**, tap “移除” (Remove) for each saved network you want forgotten while still in external mode. Refresh to confirm. Switch back to cellular and restore the hotspot, then tap “清除已保存信息” (Clear saved information) and disable VPN. Uninstall does not automatically erase Wi-Fi networks. Private backups may contain sensitive data. See [Uninstalling and retained data](install.en.md#uninstalling-and-retained-data).

## Home overlay shortcut

In “更多 → 快捷入口” (More → Shortcut), tap “授权快捷入口”, allow display over other apps, return and enable the shortcut. On the unlocked stock Home screen, tap the floating button to reopen controls or drag it to reposition. It uses a foreground service and hides on other pages, on the lock screen and when the display is off. Disabling it leaves VPN unchanged.

## UFI web panel

When VPN runs, LAN access to the stock WebUI is restricted on ports 80, 443, 8080 and 8443. UFI stays on port 2333. To use the stock WebUI, disable VPN first and allow for the change in client routing. UFI and WebUI login can trigger the stock screen lock. See the [FAQ](faq.en.md).

## Preview on a computer

From the repository root, use Node.js 18+ and npm.

```sh
npm ci
npm run build
npm run preview
```

Open the printed loopback address, normally `http://127.0.0.1:18771/`. Press Ctrl+C to stop. The preview uses mock nodes and in-memory state. Never enter real passwords or subscriptions. See the [web guide](../web-manager/ui/README.md) for custom paths and tests.

![Web panel preview using synthetic data](assets/web-preview.png)

## Build your app and backend

See [Building](building.en.md), the [native guide](../native-manager/README.md), [backend guide](../web-manager/README.md) and [device integration](device-integration.en.md). Rebuilding the APK changes the pinned identity.

## Reporting problems and device acceptance

Include the version, model, firmware, steps and sanitized error category in [GitHub Issues](https://github.com/zj-yzj/u30pro-vpn-controller/issues). Keep subscription links, Wi-Fi names, credentials, authentication digests, keys, runtime files, raw logs, backups and unredacted screenshots private.

Original code and documentation use [MIT](../LICENSE). Other components have [separate licenses](../THIRD_PARTY_NOTICES.md).
