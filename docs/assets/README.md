# Documentation illustrations

The two U30 Pro drawings illustrate the 2.2 controls. The PNGs show the actual web panel running with offline, synthetic data. None of these images are evidence of a hardware test.

| Asset | Size | Purpose |
| --- | --- | --- |
| `overview.svg` | 1200 × 516 | Personal Wi-Fi to U30 Pro to a USB client, with the hotspot off |
| `native-ui.svg` | 1200 × 476 | Home, Device and the single-node test button revealed by a swipe |
| `architecture.svg` | 1200 × 790 | Client traffic and local management paths |
| `vpn-global.png` | 1074 × 714 | Global mode on external Wi-Fi, USB, temperatures and exit check |
| `vpn-nodes.png` | 1074 × 789 | Node search, selection and manual latency measurements |
| `vpn-rule.png` | 1074 × 605 | Rule mode with a different node and cellular uplink |
| `vpn-subscription.png` | 1074 × 594 | Subscription settings with an example host and empty input |
| `web-preview.png` | 1000 × 1168 | Full offline preview of the UFI plugin |
| `wifi-choices.png` | 1074 × 398 | Scan results and controls for returning to cellular |
| `wifi-connected.png` | 1074 × 266 | Active external uplink, signal and inbound filtering status |
| `wifi-hotspot.png` | 1074 × 266 | Cellular uplink with the hotspot restored |
| `wifi-scan.png` | 1074 × 888 | Network list, connection form and saved networks |
| `wifi-start.png` | 1074 × 683 | Cellular hotspot before switching uplinks |
| `wifi-usb.png` | 1074 × 266 | Cellular uplink with the hotspot off |

## Source and review

The screen diagrams follow [MainActivity.java](../../native-manager/android/src/com/codex/u30vpn/MainActivity.java) and [Model.java](../../native-manager/android/src/com/codex/u30vpn/Model.java). They use a 240 × 240 coordinate system with a centered 164 × 164 control area. Some text and spacing are simplified for readability. The SVGs contain only local shapes, text and paint definitions.

The cropped feature screenshots come from the [offline preview](../../web-manager/ui/README.md) of the preceding RC2 build. These controls are unchanged in v2.2.0. The mock network Studio-5G replaces the first simulated SSID to illustrate a personal network. Network names, addresses, nodes, readings and subscription details are examples. The selected nodes in the two mode previews were chosen manually. Capture only the relevant panel sections after the mock action finishes, with password and subscription inputs empty. Do not use live UFI data or real credentials.

The full v2.2.0 preview shows the v2.2 plugin header. Verify the distributed file against the checksums in the current release.

Before committing new screenshots, inspect the rendered images and run `node scripts/check-publication.mjs` and `node scripts/check-doc-links.mjs` from the repository root.

Original artwork and documentation use the [MIT license](../../LICENSE). See the [third-party notices](../../THIRD_PARTY_NOTICES.md) for included components.
