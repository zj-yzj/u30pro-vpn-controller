package installer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReleaseModuleZIP verifies a built Magisk ZIP without executing its contents.
// Set U30PRO_TEST_MODULE_ZIP to the absolute path of the release asset. Only the
// host's root ownership and POSIX permissions are simulated in the temp tree.
func TestReleaseModuleZIP(t *testing.T) {
	name, ok := os.LookupEnv("U30PRO_TEST_MODULE_ZIP")
	if !ok {
		t.Skip("set U30PRO_TEST_MODULE_ZIP to verify the packaged release")
	}
	if !filepath.IsAbs(name) {
		t.Fatal("U30PRO_TEST_MODULE_ZIP must be an absolute file path")
	}
	z, err := zip.OpenReader(name)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	const update = "/data/adb/modules_update/" + ModuleID
	const live = "/data/adb/modules/" + ModuleID
	tree := &sandboxFiles{root: t.TempDir(), modeOverrides: map[string]os.FileMode{}}
	engine := NewWith(nil, tree)
	want := map[string]bool{"manifest.json": true}
	for _, p := range requiredPaths {
		want[p] = true
	}
	for _, p := range []string{"PROJECT-LICENSE", "THIRD_PARTY_NOTICES.md", "APACHE-2.0.txt", "FORGE-LICENSE.txt",
		"go/LICENSE", "meta-rules-dat/LICENSE", "yaml.v3/LICENSE", "yaml.v3/NOTICE"} {
		want["licenses/"+p] = true
	}
	for _, entry := range z.File {
		p := entry.Name
		if !want[p] || !fs.ValidPath(p) || !entry.Mode().IsRegular() || entry.UncompressedSize64 > 128<<20 {
			t.Fatalf("unexpected, duplicate or oversized ZIP entry %q", p)
		}
		delete(want, p)
		mode := os.FileMode(0600)
		if executablePath(p) {
			mode = 0700
		}
		if entry.Mode().Perm() != mode {
			t.Fatalf("ZIP permissions for %s = %o, want %o", p, entry.Mode().Perm(), mode)
		}
		tree.modeOverrides[update+"/"+p] = mode
		tree.modeOverrides[live+"/"+p] = mode
		dst := tree.Local(update + "/" + p)
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			t.Fatal(err)
		}
		src, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(src, int64(entry.UncompressedSize64)+1))
		src.Close()
		if readErr != nil || uint64(len(raw)) != entry.UncompressedSize64 {
			t.Fatalf("failed CRC or size check for %s: %v", p, readErr)
		}
		if err := os.WriteFile(dst, raw, mode); err != nil {
			t.Fatal(err)
		}
	}
	if len(want) != 0 {
		t.Fatalf("ZIP is missing files: %v", want)
	}
	manifest, digest, err := engine.packageFiles(update)
	if err != nil {
		t.Fatalf("Magisk preparation inventory: %v", err)
	}
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	props := "\n" + read(tree.Local(update+"/module.prop")) + "\n"
	if !strings.Contains(props, "\nid="+ModuleID+"\n") || !strings.Contains(props, "\nversion="+Version+"\n") {
		t.Fatal("module.prop identity differs from the Go installer")
	}
	custom := read(tree.Local(update + "/customize.sh"))
	permissions, _, found := strings.Cut(custom, "\"$MODPATH/u30setup\" prepare --module \"$MODPATH\"")
	if !found || !strings.Contains(permissions, "set_perm_recursive \"$MODPATH\" 0 0 0700 0600\n") {
		t.Fatal("customize.sh must set private permissions before prepare")
	}
	for _, f := range manifest.Files {
		if f.Mode == 0700 && !strings.Contains(permissions, "set_perm \"$MODPATH/"+f.Path+"\" 0 0 0700\n") {
			t.Fatalf("customize.sh does not restore executable mode on %s", f.Path)
		}
	}
	if !strings.Contains(read(tree.Local(update+"/service.sh")), "\"$MODDIR/u30setup\" boot --module \"$MODDIR\"") {
		t.Fatal("service.sh does not boot the module at its installed path")
	}
	// Simulate Magisk consuming customize.sh and publishing the staged directory.
	if err := os.Remove(tree.Local(update + "/customize.sh")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(tree.Local(live)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := tree.Publish(update, live); err != nil {
		t.Fatal(err)
	}
	m, installedDigest, err := engine.packageFiles(live, true)
	if err != nil || digest != installedDigest {
		t.Fatalf("Magisk boot inventory changed or failed: %v", err)
	}
	if err := engine.mkdir(stageRoot); err != nil {
		t.Fatal(err)
	}
	for _, dir := range runtimeDirs {
		if err := engine.mkdir(stageRoot + "/" + dir); err != nil {
			t.Fatal(err)
		}
	}
	for src, dst := range runtimePayload {
		r, ok := m.file(src)
		if !ok {
			t.Fatalf("absent from packaged manifest: %s", src)
		}
		if err := engine.copyPinned(live+"/"+src, stageRoot+"/"+dst, r.Bytes, r.SHA256, os.FileMode(r.Mode)); err != nil {
			t.Fatalf("staging %s: %v", src, err)
		}
	}
	supervisor := read(tree.Local(stageRoot + "/vpn-service.sh"))
	if !strings.Contains(supervisor, "BASE="+Base+"\n") || !strings.Contains(supervisor, "MODULE="+live+"\n") ||
		!strings.Contains(supervisor, upstreamCore.RawSHA256) || strings.Contains(supervisor, "@@") {
		t.Fatal("supervisor paths or core digest are inconsistent")
	}
	for _, p := range []string{"config-rule.yaml", "config-global.yaml"} {
		data := read(tree.Local(stageRoot + "/" + p))
		if !strings.Contains(supervisor, "$BASE/"+p) || !strings.Contains(supervisor, sum([]byte(data))) {
			t.Fatalf("supervisor missing staged configuration or pin: %s", p)
		}
	}
	var pins map[string]string
	if err := json.Unmarshal([]byte(read(filepath.Join("..", "..", "..", "release", "rules.json"))), &pins); err != nil {
		t.Fatal(err)
	}
	config := read(tree.Local(stageRoot + "/config-rule.yaml"))
	for _, p := range []string{"cn-ip.mrs", "cn-domain.mrs", "private-domain.mrs"} {
		dst := "/cache/rules/" + p
		if !strings.Contains(config, Base+dst) || sum([]byte(read(tree.Local(stageRoot+dst)))) != pins[p] {
			t.Fatalf("routing rule path or reviewed hash mismatch: %s", p)
		}
	}
	if upstream := os.Getenv("U30PRO_TEST_OFFLINE_CORE"); upstream != "" {
		t.Run("FreshInstallWithOfficialArchive", func(t *testing.T) {
			// Only the sandboxed package manager and network host are mocked.
			// Copy the checked real module over the normal synthetic fixture.
			e, h, fs, mod := fixtureEngine(t)
			h.installerUID = "10666"
			for _, rec := range manifest.Files {
				dst := fs.Local(mod + "/" + rec.Path)
				if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
					t.Fatal(err)
				}
				data := custom
				if rec.Path != "customize.sh" {
					data = read(tree.Local(live + "/" + rec.Path))
				}
				if err := os.WriteFile(dst, []byte(data), os.FileMode(rec.Mode)); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(fs.Local(mod+"/manifest.json"), []byte(read(tree.Local(live+"/manifest.json"))), 0600); err != nil {
				t.Fatal(err)
			}
			h.apk = []byte(read(fs.Local(mod + "/payload/U30ProVPN.apk")))
			gzPath := fs.Local(offlineCorePath)
			if err := os.MkdirAll(filepath.Dir(gzPath), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(gzPath, []byte(read(upstream)), 0600); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if r, err := e.Prepare(ctx, mod); err != nil || !r.Complete {
				t.Fatalf("prepare: %+v %v", r, err)
			}
			if err := os.Remove(fs.Local(mod + "/customize.sh")); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				if r, err := e.Boot(ctx, mod); err != nil || !r.Complete {
					t.Fatalf("boot %d: %+v %v", i, r, err)
				}
				s := read(fs.Local(Base + "/web/state.json"))
				if !strings.Contains(s, "\"desiredEnabled\":false") || !strings.Contains(s, "\"nodes\":[]") || read(fs.Local(Base+"/cache/provider.yaml")) != "proxies: []\n" {
					t.Fatal("expected empty, disabled initial state")
				}
			}
			if h.streamedInstalls != 1 {
				t.Fatalf("unexpected install count %d", h.streamedInstalls)
			}
			if r, err := e.Uninstall(ctx, mod); err != nil || !r.Complete {
				t.Fatalf("uninstall: %+v %v", r, err)
			}
		})
	}
	// Change a single byte in the scratch copy only.
	p := tree.Local(live + "/payload/rules/cn-ip.mrs")
	data := []byte(read(p))
	if len(data) == 0 || !bytes.Equal(data, []byte(read(tree.Local(stageRoot+"/cache/rules/cn-ip.mrs")))) {
		t.Fatal("staged routing data differs from package")
	}
	data[0] ^= 1
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := engine.packageFiles(live, true); ErrorCode(err) != "invalid_manifest" {
		t.Fatalf("tampered release payload was not rejected: %v", err)
	}
	t.Logf("checked %d manifest records, staged %d pinned runtime files, rejected modified MRS", len(m.Files), len(runtimePayload))
}
