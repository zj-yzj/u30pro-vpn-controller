# U30 Pro native VPN controller

The v2.2.0-rc.2 prerelease (version code 14) provides the Java touchscreen companion to the on-device manager. It targets the U30 Pro's physically circular 240 × 240 panel. Interactive controls fit inside a centered 164 × 164 pixel safe area.

This directory contains the everyday control app and its standalone build. The separate [Android installer](../installer-app/README.md) and Magisk ZIP provide installation for the fixed device profile. Prepare root and Magisk first, then follow [Installation and recovery](../docs/install.en.md) ([中文](../docs/install.md)). This candidate supports fresh installations and [upgrades from official v1.3.0](../docs/upgrade.en.md) only. Hardware acceptance is pending.

Use Magisk's module Action or the installer's Open control button after reboot. First installation has an empty node list and VPN off. Enter your own URL through the existing UFI plugin before enabling; the circular Subscription page updates an already saved URL. The optional overlay needs separate user consent.

## On-device controls

- Home: enable or disable VPN, check the reported state, current exit, compact battery/temperature/USB/AP telemetry, one-tap switch between Rule (`规则分流`) and Global (`全局代理`) modes, and open Nodes, Device, or More.
- Device: inspect read-only battery/SoC temperatures and direct-power protection status, toggle the stock Wi-Fi AP or switch between 5G cellular and external Wi-Fi STA uplink (USB-guarded to prevent lockout, with one-tap return to `5G + AP`), and trigger on-demand exit connectivity diagnostics (`check-health`).
- Nodes: tap a row to select it. Left-swipe an ordinary node to reveal its separate test button; right-swipe closes it. Only that node is tested. Auto uses the most recent complete manual measurement to prefer an exit and has no individual test button.
- Bottom Test tests the whole list. Test actions require VPN to be running and never start it implicitly. Progress and delay results appear in the list.
- More: update the subscription already saved by the root-side manager, configure the optional Home-screen shortcut (whose badge reflects live state and routing mode), manually refresh status, or exit. Enter a new subscription URL through the existing web manager.

Fresh installations use Rule mode. Upgrades from v1.3.0 use Global mode, keep the previous node choice and leave VPN off. Rule and Global retain separate manual choices. To control the hotspot, first confirm UFI access over a trusted USB data connection and save the stock admin password under “外接 Wi-Fi”. The plugin keeps an authentication digest on the device. It is not required for basic VPN use. Joining external Wi-Fi turns off the hotspot. Use the web panel to scan, connect or remove personal networks. 802.1X is unsupported. See [External Wi-Fi](../docs/usage.en.md#external-wi-fi) before uninstalling.

External node measurements are initiated manually. Foreground refreshes and the optional shortcut poll local status; they do not initiate measurements, change a node or download a subscription. Manual exit checks, subscription updates, DNS checks on Wi-Fi join and normal VPN traffic use the network. Exiting the activity leaves the gateway's selected state unchanged.

## Permissions and trust

The APK requests Android overlay, foreground-service, special-use foreground-service and boot-completed permissions. It has no INTERNET permission and does not request direct root access. The optional shortcut requires explicit user authorization, appears only on the unlocked factory Home screen, and hides while the screen is off or another page is focused.

Commands use the local abstract Unix socket and existing encrypted request protocol. The app requires a root peer. The bridge checks that Package Manager reports the controller as the only application for the trusted UID. The root-side bridge validates the caller's UID, package identity and pinned APK. A new build or signing identity needs corresponding root-side trust provisioning.

Android updates require the same signing certificate as the installed app. Release signing uses a dedicated identity outside the checkout. The installer checks the release APK against its pinned digest and records its actual UID and path. It accepts an existing controller for upgrade only after verifying the official v1.3.0 installation. Coordinate later signer/APK-pin changes with the installation and recovery procedure.

## Build

Use PowerShell 7, JDK 17 or later, Android API 35 `android.jar`, and Android build-tools 35 or a compatible later version. Node.js 18 or later is optional for geometry checks. No Gradle, Maven, npm dependencies or build-time downloads are required.

With `JAVA_HOME` and `ANDROID_SDK_ROOT` set to your own JDK and SDK directories, run from this directory:

```powershell
./build.ps1
./build.ps1 -TestOnly
```

`ANDROID_HOME` is accepted when `ANDROID_SDK_ROOT` is absent. SDK discovery uses `platforms/android-35/android.jar` and the highest installed stable build-tools version. All paths can instead be explicit:

```powershell
./build.ps1 -JavaHome $jdkHome -AndroidJar $androidJar -BuildTools $buildTools -OutputDir $outputDir
```

The default output directory is `build/`. Parent directories are created automatically. Each run uses a fresh work directory to prevent stale classes from entering an APK. `TestOnly` compiles Android sources and runs the crypto and swipe host tests without creating an APK.

The default full build produces **`U30ProVPN-unsigned.apk`** and `build-manifest.json`. It does not discover, generate or read a signing identity. An unsigned APK cannot be installed normally. To sign using an identity you supply explicitly:

```powershell
./build.ps1 -JavaHome $jdkHome -AndroidJar $androidJar -BuildTools $buildTools `
  -Keystore $keystore -KeystorePasswordFile $passwordFile -KeyAlias $alias
```

All three signing parameters are required together. The password file is passed directly to Android's APK signer and is not printed by this script. Use a keystore whose key password matches its store password. Explicit signing additionally produces `U30ProVPN.apk` and a public signature-verification report. Keep your keystore and password file outside the published source tree.

## Verification

```powershell
node ./android/tests/round-screen-geometry.mjs
./tests/BuildScriptSmokeTest.ps1 -JavaHome $jdkHome -AndroidJar $androidJar `
  -BuildTools $buildTools -OutputDir $freshOutputDir
```

The smoke test requires a fresh output directory, runs both TestOnly and a full unsigned build, checks the artifact checksum, verifies the absence of an APK signature and checks that no signing directory was created. Host tests cover Java encryption and the swipe intent state machine. Geometry checks bound the round-screen controls and shortcut corners. See [Testing](../docs/testing.en.md) for the full test scope and device-validation record.

`android/tests/round-screen-preview.html` contains no screenshot or embedded image. This offline viewer lets you select your own local screenshot, apply a circular mask and inspect safe-area guides without uploading the image.

Original project code is provided under the repository's MIT license. See repository third-party notices for separately licensed components.
