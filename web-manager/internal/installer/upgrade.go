package installer

import (
	"context"
	"encoding/hex"
	"os"
	"strings"
	"time"
)

const (
	liveModule   = "/data/adb/modules/" + ModuleID
	updateModule = "/data/adb/modules_update/" + ModuleID
	oldJournal   = "/data/adb/.u30pro-vpn-install-1.3.0.json"
	oldStage     = "/data/adb/.u30pro-vpn-install-1.3.0"
)

// These pins come from the public v1.3.0 ZIP, never from a device or CLI flag.
// At boot Magisk has already replaced the old module, including its manifest.
type legacyPins struct {
	manifest, apk string
	files         []FileRecord
}

func stockV130() legacyPins {
	return legacyPins{
		manifest: "0769e6e6f4a14814766523471db872a395502f0fdaa3ef8c6ca38163ac7b46fb",
		apk:      "a7eba9f10d145808acf6ed92b19a19a93b95c8a967b4f4f5d876911d58cc4fa3",
		files: []FileRecord{
			{"config.yaml", 1169, "90f55053ca4c9b6f13224542f16eca200a5b671bc49437ceb74d8581e3dcb10a", 0600},
			{"control.sh", 2092, "f2e4c223c06f7fcf8ff925217ee1e1540a0b1c12d75f935d5b80751dd73f6417", 0700},
			{"vpn-service.sh", 12648, "7b1e4da9f6835376896803e0018463d25becf603a832ea30c12fadcf96c9d530", 0700},
			{"native-ui/webbridge", 3473568, "659f465bec829445696329202515f48305aafd4b4a1824744a8b07b4c5c42341", 0700},
			{"webctl", 7012512, "c4ddd15ac2f93ae17f43ae21086e5c026e01aee61470255edd76cafbb2348d10", 0700},
		},
	}
}

func validInstance(s string) bool {
	_, err := hex.DecodeString(s)
	return len(s) == 32 && err == nil && strings.ToLower(s) == s
}
func preUpgradeBackup(instance string) string { return "/data/adb/u30pro-vpn-pre-1.3.0-" + instance }

func (e *Engine) legacyOwner() (journal, error) {
	var old journal
	b, err := e.read(oldJournal, 8192)
	if err != nil || !e.fs.Safe(oldJournal, 0600, false) || e.exists(oldStage) || decodeStrict(b, &old) != nil ||
		old.Schema != 1 || old.Phase != "COMMITTED" || old.ModuleID != ModuleID || old.Version != "1.3.0" ||
		!validInstance(old.Instance) || old.ManifestSHA256 != e.legacy.manifest || old.APKSHA256 != e.legacy.apk || old.Backup != "" {
		return journal{}, problem("upgrade_source_invalid")
	}
	return old, nil
}

// Caller holds the setup lock. Do not attempt to create a missing manager lock
// or take ownership of an arbitrary directory at the well-known Base path.
func (e *Engine) lockLegacy(src string, old journal) (func(), error) {
	if e.ownerAt(src, old) != nil {
		return nil, problem("upgrade_source_invalid")
	}
	for _, d := range []string{"web", "cache", "native-ui", "log", "runtime"} {
		if !e.fs.Safe(src+"/"+d, 0700, true) {
			return nil, problem("unsafe_storage")
		}
	}
	lock := src + "/web/manager.lock"
	if !e.fs.Safe(lock, 0600, false) {
		return nil, problem("unsafe_storage")
	}
	release, err := e.host.Lock(e.fs.Local(lock))
	if err != nil {
		return nil, problem("busy")
	}
	return release, nil
}

func (e *Engine) legacyData(src string) (trust, error) {
	var t trust
	for _, r := range e.legacy.files {
		dst := src + "/" + r.Path
		if !e.fs.Safe(dst, os.FileMode(r.Mode), false) || verifyFile(e.fs.Local(dst), r.Bytes, r.SHA256) != nil {
			return t, problem("upgrade_source_invalid")
		}
	}
	if !e.fs.Safe(src+"/mihomo", 0700, false) || verifyFile(e.fs.Local(src+"/mihomo"), e.core.RawBytes, e.core.RawSHA256) != nil {
		return t, problem("upgrade_source_invalid")
	}
	b, err := e.read(src+"/native-ui/trust.json", 4096)
	if err != nil || !e.fs.Safe(src+"/native-ui/trust.json", 0600, false) || decodeStrict(b, &t) != nil || t.Schema != 1 ||
		t.PackageName != PackageName || t.UID < 10000 || !validAPKPath(t.APKPath) || t.APKSHA256 != e.legacy.apk {
		return t, problem("upgrade_source_invalid")
	}
	state, err := e.read(src+"/state", 128)
	if err != nil || !e.fs.Safe(src+"/state", 0600, false) || strings.TrimSpace(string(state)) != "STOPPED" || e.exists(src+"/lock") {
		return t, problem("upgrade_vpn_active")
	}
	if e.manager(e.fs.Local(src)).ValidateV130() != nil {
		return t, problem("upgrade_data_invalid")
	}
	return t, nil
}

func (e *Engine) checkUpgrade(ctx context.Context) (journal, error) {
	var zero journal
	if !e.fs.Safe("/data/adb/modules", 0, true) || !e.fs.Safe(liveModule, 0, true) ||
		e.exists(liveModule+"/remove") || e.exists(liveModule+"/disable") || e.exists(liveModule+"/update") ||
		!e.fs.Safe(lockPath, 0600, false) {
		return zero, problem("upgrade_source_invalid")
	}
	unlock, err := e.host.Lock(e.fs.Local(lockPath))
	if err != nil {
		return zero, problem("busy")
	}
	defer unlock()
	old, err := e.legacyOwner()
	if err != nil {
		return zero, err
	}
	if e.exists(preUpgradeBackup(old.Instance)) {
		return zero, problem("upgrade_backup_exists")
	}
	// The old module is intact only while customize.sh is running.
	var m Manifest
	raw, err := e.read(liveModule+"/manifest.json", 1<<20)
	if err != nil || !e.fs.Safe(liveModule+"/manifest.json", 0600, false) || sum(raw) != old.ManifestSHA256 ||
		decodeStrict(raw, &m) != nil || m.Version != old.Version || m.Schema != 1 || m.ModuleID != ModuleID {
		return zero, problem("upgrade_source_invalid")
	}
	for _, parent := range []string{"/payload", "/licenses", "/licenses/go", "/licenses/yaml.v3"} {
		if !e.fs.Safe(liveModule+parent, 0, true) {
			return zero, problem("upgrade_source_invalid")
		}
	}
	for _, r := range m.Files {
		p := liveModule + "/" + r.Path
		if r.Path == "customize.sh" && !e.exists(p) {
			continue
		}
		if !e.fs.Safe(p, os.FileMode(r.Mode), false) || verifyFile(e.fs.Local(p), r.Bytes, r.SHA256) != nil {
			return zero, problem("upgrade_source_invalid")
		}
	}
	release, err := e.lockLegacy(Base, old)
	if err != nil {
		return zero, err
	}
	defer release()
	t, err := e.legacyData(Base)
	if err != nil {
		return zero, err
	}
	actual, ok, err := e.packageIdentity(ctx, old.APKSHA256)
	if err != nil || !ok || actual != t {
		return zero, problem("package_mismatch")
	}
	return old, nil
}

// Install in place only after a durable intent and an exact old package match.
// Android may finish the operation after a timeout. Re-read the package before
// doing anything else, including on a retry after an interrupted boot.
func (e *Engine) upgradeController(ctx context.Context, module string, apk FileRecord, j *journal, old trust) error {
	current, ok, err := e.packageIdentity(ctx, j.APKSHA256)
	if err == nil && ok {
		if j.Phase != "APK_REQUESTED" && j.Phase != "APK_INSTALLED" || current.UID != old.UID {
			return problem("package_mismatch")
		}
	} else {
		if j.Phase != "APK_REQUESTED" {
			return problem("package_mismatch")
		}
		prev, present, err := e.packageIdentity(ctx, old.APKSHA256)
		if err != nil || !present || prev != old {
			return problem("package_mismatch")
		}
		call, cancel := context.WithTimeout(ctx, 90*time.Second)
		_, _ = e.host.InstallAPK(call, e.fs.Local(module+"/payload/U30ProVPN.apk"), apk.Bytes, true)
		cancel()
		current, ok, err = e.packageIdentity(ctx, j.APKSHA256)
		if err != nil || !ok || current.UID != old.UID {
			return problem("package_install_failed")
		}
	}
	if j.Phase != "APK_INSTALLED" {
		return e.phase(j, "APK_INSTALLED")
	}
	return nil
}

// No live files are edited during preparation. Revalidate after reboot with
// both locks held. Stage and validate all data before touching Android's APK.
// The two no-replace renames may be interrupted independently. Their exact
// owner markers and the journal authorize continuation, never a wildcard.
func (e *Engine) resumeV130(ctx context.Context, module string, m Manifest, j *journal) error {
	old, err := e.legacyOwner()
	if err != nil || old.Instance != j.Instance {
		return problem("upgrade_source_invalid")
	}
	switch j.Phase {
	case "PREPARED", "RUNTIME_READY", "APK_REQUESTED", "APK_INSTALLED":
	default:
		return problem("unknown_ownership")
	}
	backup := preUpgradeBackup(old.Instance)
	src := Base
	if e.exists(backup) {
		if j.Phase != "APK_INSTALLED" {
			return problem("upgrade_backup_exists")
		}
		src = backup
	}
	unlock, err := e.lockLegacy(src, old)
	if err != nil {
		return err
	}
	defer unlock()
	t, err := e.legacyData(src)
	if err != nil {
		return err
	}
	if err = e.networkProfile(ctx); err != nil {
		return err
	}
	sockets, err := e.run(ctx, "/system/bin/ss", "-H", "-xl")
	if err != nil || strings.Contains(sockets, "codex_u30vpn_v1") {
		return problem("busy")
	}
	if j.Phase == "PREPARED" || j.Phase == "RUNTIME_READY" {
		actual, ok, err := e.packageIdentity(ctx, old.APKSHA256)
		if err != nil || !ok || actual != t {
			return problem("package_mismatch")
		}
	}
	published := src == backup && e.exists(Base)
	if published {
		if e.exists(stageRoot) || e.verifyRuntime(Base, m, *j) != nil {
			return problem("unknown_ownership")
		}

	} else {
		if !e.exists(journalPath) {
			free, err := e.host.FreeBytes(e.fs.Local("/data/adb"))
			if err != nil || free < uint64(e.core.RawBytes*2)+(32<<20) {
				return problem("insufficient_space")
			}
			if err = e.save(journalPath, *j); err != nil {
				return err
			}
		}
		if !e.exists(stageRoot) && j.Phase != "PREPARED" {
			return problem("unknown_ownership")
		}
		if err = e.stageRuntime(module, m, *j, src); err != nil {
			return err
		}
		if j.Phase == "PREPARED" {
			if err = e.phase(j, "RUNTIME_READY"); err != nil {
				return err
			}
		}
		if j.Phase == "RUNTIME_READY" {
			if err = e.phase(j, "APK_REQUESTED"); err != nil {
				return err
			}
		}
	}
	// Lock the new manager inode before publication. The lock travels with
	// the directory and excludes plugin writes until trust has been saved.
	dst := stageRoot
	if published {
		dst = Base
	}
	lock := dst + "/web/manager.lock"
	if !e.fs.Safe(lock, 0600, false) {
		return problem("unsafe_storage")
	}
	release, err := e.host.Lock(e.fs.Local(lock))
	if err != nil {
		return problem("busy")
	}
	defer release()
	if e.manager(e.fs.Local(dst)).VerifyV130(e.fs.Local(src)) != nil {
		return problem("upgrade_data_invalid")
	}
	apk, _ := m.file("payload/U30ProVPN.apk")
	if err = e.upgradeController(ctx, module, apk, j, t); err != nil {
		return err
	}
	if published {
		return e.ensurePackage(ctx, module, j, apk)
	}
	if src == Base {
		if err = e.fs.Publish(Base, backup); err != nil {
			return problem("storage_failed")
		}
	}
	if err = e.fs.Publish(stageRoot, Base); err != nil {
		return problem("storage_failed")
	}
	return e.ensurePackage(ctx, module, j, apk)
}
