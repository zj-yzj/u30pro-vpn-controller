package installer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"u30pro/webmanager/internal/manager"
	"u30pro/webmanager/internal/subscription"
)

const oldInstance = "00112233445566778899aabbccddeeff"
const oldAPK = "/data/app/fixture/" + PackageName + "-fixture/base.apk"

type upgradeFixture struct {
	e                  *Engine
	h                  *fakeHost
	disk               *sandboxFiles
	old                manager.State
	key, provider, raw []byte
}

func (x *upgradeFixture) put(t *testing.T, p string, b []byte) {
	t.Helper()
	dest := x.disk.Local(p)
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, b, 0600); err != nil {
		t.Fatal(err)
	}
}
func (x *upgradeFixture) get(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(x.disk.Local(p))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Read test assets only. Never execute a binary or shell script in either ZIP.
func (x *upgradeFixture) unpack(t *testing.T, name, root string) {
	t.Helper()
	if !filepath.IsAbs(name) {
		t.Fatal("expected absolute ZIP path")
	}
	archive, err := zip.OpenReader(name)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	seen := map[string]bool{}
	for _, f := range archive.File {
		if !fs.ValidPath(f.Name) || strings.ContainsAny(f.Name, ":\\") || !f.Mode().IsRegular() || seen[f.Name] || f.UncompressedSize64 > 128<<20 {
			t.Fatal("unexpected ZIP entry")
		}
		seen[f.Name] = true
		rd, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(io.LimitReader(rd, int64(f.UncompressedSize64)+1))
		rd.Close()
		if err != nil || uint64(len(raw)) != f.UncompressedSize64 {
			t.Fatal("ZIP size/CRC failure")
		}
		if root == liveModule && f.Name == "customize.sh" {
			continue
		}
		x.put(t, root+"/"+f.Name, raw)
	}
}

func newUpgrade(t *testing.T, real bool) *upgradeFixture {
	t.Helper()
	e, h, d, _ := fixtureEngine(t)
	x := &upgradeFixture{e: e, h: h, disk: d}
	// fixtureEngine creates a synthetic target package. Move it to the
	// Magisk staging location before populating the old, live installation.
	if err := os.MkdirAll(filepath.Dir(d.Local(updateModule)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := d.Publish(liveModule, updateModule); err != nil {
		t.Fatal(err)
	}
	if real {
		x.unpack(t, os.Getenv("U30PRO_TEST_V130_ZIP"), liveModule)
		x.unpack(t, os.Getenv("U30PRO_TEST_MODULE_ZIP"), updateModule)
		h.apk = x.get(t, updateModule+"/payload/U30ProVPN.apk")
		if err := os.MkdirAll(d.Local(Base), 0700); err != nil {
			t.Fatal(err)
		}
		if found, err := loadOfflineCore(os.Getenv("U30PRO_TEST_OFFLINE_CORE"), e.core, d.Local(Base+"/mihomo")); !found || err != nil {
			t.Fatal("missing or unexpected pinned upstream core")
		}
	} else {
		raw, _, pin := coreFixture()
		e.core = pin
		x.put(t, Base+"/mihomo", raw)
		for _, p := range []string{"/licenses/go", "/licenses/yaml.v3"} {
			if err := os.MkdirAll(d.Local(liveModule+p), 0700); err != nil {
				t.Fatal(err)
			}
		}
		m := Manifest{Schema: 1, Version: "1.3.0", ModuleID: ModuleID}
		for i, r := range e.legacy.files {
			b := []byte("previous " + r.Path)
			r.Bytes, r.SHA256 = int64(len(b)), sum(b)
			e.legacy.files[i] = r
			r.Path = "payload/" + filepath.Base(r.Path)
			x.put(t, liveModule+"/"+r.Path, b)
			m.Files = append(m.Files, r)
		}
		prev := []byte("previous apk")
		e.legacy.apk = sum(prev)
		x.put(t, liveModule+"/payload/U30ProVPN.apk", prev)
		manifest, _ := json.Marshal(m)
		e.legacy.manifest = sum(manifest)
		x.put(t, liveModule+"/manifest.json", manifest)
	}
	for _, p := range []string{"web", "cache", "log", "runtime", "native-ui"} {
		if err := os.MkdirAll(d.Local(Base+"/"+p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range e.legacy.files {
		x.put(t, Base+"/"+r.Path, x.get(t, liveModule+"/payload/"+filepath.Base(r.Path)))
	}
	x.put(t, lockPath, nil)
	x.put(t, Base+"/web/manager.lock", nil)
	x.put(t, Base+"/state", []byte("STOPPED\n"))
	x.put(t, oldAPK, x.get(t, liveModule+"/payload/U30ProVPN.apk"))
	h.installed = true
	h.installerUID = "10666"
	old := journal{Schema: 1, Version: "1.3.0", ModuleID: ModuleID, ManifestSHA256: e.legacy.manifest, APKSHA256: e.legacy.apk, Instance: oldInstance, Phase: "PREPARED"}
	if e.save(Base+"/installation.json", old) != nil {
		t.Fatal("owner")
	}
	old.Phase = "COMMITTED"
	if e.save(oldJournal, old) != nil || e.save(Base+"/native-ui/trust.json", trust{1, PackageName, 10123, oldAPK, e.legacy.apk}) != nil {
		t.Fatal("old trust")
	}
	if err := e.manager(d.Local(Base)).Bootstrap(); err != nil {
		t.Fatal(err)
	}
	x.key = x.get(t, Base+"/web/private-key.pem")
	n, err := subscription.Normalize([]byte("proxies: [{name: First, type: http, server: a.example.com, port: 443}, {name: Second, type: http, server: b.example.com, port: 443}]"))
	if err != nil {
		t.Fatal(err)
	}
	x.old = manager.State{Schema: 1, SelectedID: n.Nodes[1].ID, Nodes: n.Nodes, SubscriptionURL: "https://example.org/profile", UpdatedAt: "2026-10-19T08:00:00Z"}
	x.raw, err = json.Marshal(x.old)
	if err != nil {
		t.Fatal(err)
	}
	x.provider = n.Provider
	x.put(t, Base+"/web/state.json", x.raw)
	x.put(t, Base+"/cache/provider.yaml", x.provider)
	return x
}
func (x *upgradeFixture) stage(t *testing.T) {
	t.Helper()
	r, err := x.e.Prepare(context.Background(), updateModule)
	if err != nil || !r.RebootRequired {
		t.Fatalf("prepare: %+v %v", r, err)
	}
	if !bytes.Equal(x.raw, x.get(t, Base+"/web/state.json")) || x.e.exists(journalPath) || x.h.streamedInstalls != 0 {
		t.Fatal("prepare modified the old runtime")
	}
	if err := os.Remove(x.disk.Local(updateModule + "/customize.sh")); err != nil {
		t.Fatal(err)
	}
	if err := x.disk.Publish(liveModule, liveModule+"-retired"); err != nil {
		t.Fatal(err)
	}
	if err := x.disk.Publish(updateModule, liveModule); err != nil {
		t.Fatal(err)
	}
}
func (x *upgradeFixture) finish(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	backup := preUpgradeBackup(oldInstance)
	for i := 0; i < 2; i++ {
		r, err := x.e.Boot(ctx, liveModule)
		if err != nil || !r.Complete {
			t.Fatalf("upgrade boot %d: %+v %v", i, r, err)
		}
		var s manager.State
		if json.Unmarshal(x.get(t, Base+"/web/state.json"), &s) != nil || s.SubscriptionURL != x.old.SubscriptionURL || s.UpdatedAt != x.old.UpdatedAt || s.SelectedID != x.old.SelectedID || s.GlobalSelectedID != s.SelectedID || s.RuleSelectedID != s.SelectedID || len(s.Nodes) != 2 || s.Nodes[1].Name != "Second" || s.DesiredEnabled || s.RoutingMode != "global" || string(x.get(t, Base+"/web/routing-mode")) != "global\n" {
			t.Fatal("migration lost configuration")
		}
		if !bytes.Equal(x.raw, x.get(t, backup+"/web/state.json")) {
			t.Fatal("original data not retained")
		}
		for _, dir := range []string{Base, backup} {
			if !bytes.Equal(x.key, x.get(t, dir+"/web/private-key.pem")) || !bytes.Equal(x.provider, x.get(t, dir+"/cache/provider.yaml")) {
				t.Fatal("identity or provider mismatch")
			}
		}
		if x.h.streamedInstalls != 1 || !bytes.Equal(x.h.apk, x.get(t, oldAPK)) || strings.Contains(strings.Join(x.h.calls, "\n"), "pm uninstall") {
			t.Fatal("expected exactly one in-place update")
		}
	}
	if r, err := x.e.Uninstall(ctx, liveModule); err != nil || !r.Complete || !bytes.Equal(x.raw, x.get(t, backup+"/web/state.json")) {
		t.Fatal("uninstall lost original backup", err)
	}
}

func TestReleaseUpgradeV130(t *testing.T) {
	for _, k := range []string{"U30PRO_TEST_MODULE_ZIP", "U30PRO_TEST_V130_ZIP", "U30PRO_TEST_OFFLINE_CORE"} {
		if os.Getenv(k) == "" {
			t.Skip("set both release ZIP paths and offline core to run")
		}
	}
	x := newUpgrade(t, true)
	x.stage(t)
	x.finish(t)
	t.Log("v1.3.0 and candidate archives: verified offline upgrade, global selection, subscription, key, backup, second boot and uninstall")
}

type interruptedPublish struct {
	*sandboxFiles
	after string
}

func (d *interruptedPublish) Publish(src, dst string) error {
	if err := d.sandboxFiles.Publish(src, dst); err != nil {
		return err
	}
	if d.after == src {
		d.after = ""
		return errors.New("simulated interruption after rename")
	}
	return nil
}

func TestUpgradeV130Resume(t *testing.T) {
	for _, step := range []string{"PREPARED", "RUNTIME_READY", "APK_REQUESTED", "APK_INSTALLED", Base, stageRoot, "TRUST_READY", "COMMITTED"} {
		t.Run(filepath.Base(step), func(t *testing.T) {
			x := newUpgrade(t, false)
			x.stage(t)
			if step == Base || step == stageRoot {
				x.e.fs = &interruptedPublish{x.disk, step}
			} else {
				x.disk.failPhase = step
			}
			if _, err := x.e.Boot(context.Background(), liveModule); err == nil {
				t.Fatal("expected interruption")
			}
			x.finish(t)
		})
	}
}

func TestUpgradeV130RejectsCollisions(t *testing.T) {
	for _, kind := range []string{"modified", "wrong-package", "unknown-owner", "disabled", "pending", "removing", "busy", "partial", "active", "backup", "stale", "unsafe", "disk", "stage-changed", "replaced-package", "changed-uid", "bridge", "published-corrupt"} {
		t.Run(kind, func(t *testing.T) {
			x := newUpgrade(t, false)
			ctx := context.Background()
			switch kind {
			case "modified":
				x.put(t, Base+"/config.yaml", []byte("changed"))
			case "wrong-package":
				x.put(t, oldAPK, []byte("unknown"))
			case "unknown-owner":
				x.put(t, Base+"/installation.json", []byte("{}"))
			case "disabled":
				x.put(t, liveModule+"/disable", nil)
			case "pending":
				x.put(t, liveModule+"/update", nil)
			case "removing":
				x.put(t, liveModule+"/remove", nil)
			case "busy":
				release, _ := x.h.Lock(x.disk.Local(Base + "/web/manager.lock"))
				defer release()
			case "partial":
				x.put(t, Base+"/web/txn-journal.json", nil)
			case "active":
				x.put(t, Base+"/state", []byte("RUNNING\n"))
			case "backup":
				x.put(t, preUpgradeBackup(oldInstance)+"/existing", nil)
			case "stale":
				x.put(t, oldJournal, []byte("{}"))
			case "unsafe":
				x.disk.unsafePath = Base + "/native-ui/trust.json"
			case "disk":
				x.h.space = 1
			case "published-corrupt":
				x.stage(t)
				x.e.fs = &interruptedPublish{x.disk, stageRoot}
				if _, err := x.e.Boot(ctx, liveModule); err == nil {
					t.Fatal("expected published interruption")
				}
				x.put(t, Base+"/web/state.json", nil)
				if _, err := x.e.Boot(ctx, liveModule); err == nil || !bytes.Equal(x.raw, x.get(t, preUpgradeBackup(oldInstance)+"/web/state.json")) {
					t.Fatal("corrupt migration accepted or backup lost")
				}
				return
			default:
				x.stage(t)
				switch kind {
				case "stage-changed":
					x.put(t, Base+"/state", []byte("RUNNING\n"))
				case "replaced-package":
					x.put(t, oldAPK, []byte("foreign"))
				case "changed-uid":
					x.h.uid = "10444"
				case "bridge":
					x.h.bridgeLingers = true
				}
				if _, err := x.e.Boot(ctx, liveModule); err == nil {
					t.Fatal("unsafe boot accepted")
				}
			}
			if _, err := x.e.Prepare(ctx, updateModule); err == nil {
				t.Fatal("collision accepted")
			}
			if x.e.exists(journalPath) || x.h.streamedInstalls != 0 || !bytes.Equal(x.raw, x.get(t, Base+"/web/state.json")) {
				t.Fatal("source modified")
			}
		})
	}
}

func TestUpgradeV130PackageResults(t *testing.T) {
	for _, kind := range []string{"refused", "completed-after-timeout", "uid-changed", "unexpected-apk", "destination-busy"} {
		t.Run(kind, func(t *testing.T) {
			x := newUpgrade(t, false)
			x.stage(t)
			ctx := context.Background()
			switch kind {
			case "refused":
				x.h.rejectUpdate = true
			case "completed-after-timeout":
				x.h.lateCompletion = true
				x.finish(t)
				return
			case "uid-changed":
				x.h.changeUID = true
			case "unexpected-apk":
				x.h.unknownAPK = true
			case "destination-busy":
				release, _ := x.h.Lock(x.disk.Local(stageRoot + "/web/manager.lock"))
				defer release()
			}
			if _, err := x.e.Boot(ctx, liveModule); err == nil {
				t.Fatal("expected rejection")
			}
			if !bytes.Equal(x.raw, x.get(t, Base+"/web/state.json")) || !bytes.Equal(x.key, x.get(t, Base+"/web/private-key.pem")) || x.e.exists(preUpgradeBackup(oldInstance)) {
				t.Fatal("old runtime changed")
			}
			if kind == "refused" {
				x.h.rejectUpdate = false
				x.finish(t)
			}
		})
	}
}
