# U30 Pro Android installer

**v2.2.0 supports fresh installations and upgrades from the official v1.3.0 release on rooted MU5358 / B23.** Read [Installation and recovery](../docs/install.en.md) first. Upgrades from RC1, RC2 and other versions are unsupported. Keep those modules and their matching plugins in place.

To upgrade, turn off VPN, wait for any tasks to finish and keep the installed module and control app in place. Install this APK over the old installer, open it and tap **安装 / 升级**. Once the module is staged, leave the settings unchanged, keep VPN off and reboot. Confirm the controller version and subscription, then import the matching UFI plugin before enabling VPN.

The APK checks both Magisk module directories before calling Magisk. A pending update, removal or disabled module stops the process. The APK checks the active module’s metadata against the official v1.3.0 ZIP. The root helper verifies the installation and user data separately. Prefer the APK for upgrades because Magisk can replace staged content for the same module ID before a manually installed ZIP runs its checks.

This separate `com.codex.u30vpn.installer` application embeds the exact release
Magisk ZIP supplied at build time. It requires existing, compatible Magisk 28.1
or later and user-approved `su` access. It calls the documented
`magisk --install-module` command. Magisk manages its own module directories.
Both the ZIP and APK entry points require a reboot.

The APK requests **no INTERNET permission**. For a fresh installation, the root helper checks the U30 Pro’s `/sdcard/Download/mihomo-android-arm64-v8-v1.19.32.gz` first. If the file is absent or read access is restricted, it attempts a download from the pinned HTTPS location. A readable file that fails verification stops installation. Both paths check the compressed and decompressed sizes and SHA-256. For the [official file and verification details](../docs/install.en.md#mihomo-core), see the installation guide. The APK only installs its embedded module.

The central 164 x 164 pixel area of the 240 x 240 circular screen contains all
content and controls. Installation runs on one process-wide worker. Closing the
activity only disconnects its UI observer. A 10-minute module-command deadline,
lost process, missing project stage marker or incomplete output produces an
unknown outcome. That state blocks repeat installation and instructs the user to
inspect Magisk. It does not assert that Magisk stopped or rolled anything back.
Root output is never displayed verbatim or written to app logs.

A zero exit plus the exact `U30PRO_MODULE_STAGED` output line marks the module
as staged and enables the reboot button. Boot reconciliation runs after reboot.
The installer remembers the staged ZIP hash and boot count. A previous v1.3.0
stage that has already rebooted can proceed to preflight. An unresolved
transaction blocks repeat installation, even after updating the APK.
The installer disables **打开控制** during staging and while awaiting reboot.
The everyday app is `com.codex.u30vpn`. Installation checks its exact package name, unique UID, APK path and SHA-256 so it can coexist with the installer.

Build without Gradle using PowerShell 7, JDK 17+, Android Platform 35 and Android
Build Tools 35. Supply explicit local toolchain paths or standard SDK environment
variables:

```powershell
./installer-app/tests.ps1 -JavaHome $env:JAVA_HOME -OutputDir /absolute/external/host-tests
./installer-app/build.ps1 -JavaHome $env:JAVA_HOME -AndroidJar /path/android.jar -BuildTools /path/build-tools -ModuleZip /path/U30ProVPN.zip -OutputDir /absolute/external/apk-output
```

The module must contain one root `module.prop` with version `2.2.0`.
The builder generates `BuildConfig` with that version and the exact copied ZIP
size/hash, runs host tests, and writes `U30ProVPNInstaller-unsigned.apk` and
`build-manifest.json`. Android source minSdk is 26, targetSdk is 35 and the
versionCode is 220003. Only build-time Java constants can select the embedded ZIP.

To sign the APK, pass all of `-Keystore`, `-KeystorePasswordFile`, `-KeyAlias`.
The script never searches for or creates an identity. Signed output is
`U30ProVPNInstaller.apk`; `signature-verification.txt` contains public APK
signature verification and certificate fingerprints. The build manifest hashes
the final signed bytes and records the embedded module's identity. Release
licenses and notices travel inside the embedded module ZIP.

Hardware installation, upgrade, networking and removal remain unverified for this release. Host tests check file preservation on asset corruption/truncation/size
overflow, upgrade metadata, legacy stage handling, fixed error messages,
argument quoting, Magisk version/CLI validation, stage-result rules,
repeat/timeout state safety, a real subprocess output flood and deadline. See
[Testing](../docs/testing.en.md) for the full test scope and device-validation record.
