package installer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineCoreVerification(t *testing.T) {
	for _, scenario := range []string{"absent", "valid", "tampered", "directory", "wrong-raw", "extra"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			src, dst := filepath.Join(dir, "core.gz"), filepath.Join(dir, "out")
			_, gz, pin := coreFixture()
			switch scenario {
			case "tampered":
				gz[0] ^= 1
			case "extra":
				gz = append(gz, 0)
			case "wrong-raw":
				pin.RawSHA256 = pin.CompressedSHA256
			}
			if scenario == "directory" {
				if err := os.Mkdir(src, 0700); err != nil {
					t.Fatal(err)
				}
			} else if scenario != "absent" {
				if err := os.WriteFile(src, gz, 0600); err != nil {
					t.Fatal(err)
				}
			}
			found, err := loadOfflineCore(src, pin, dst)
			if found != (scenario != "absent") {
				t.Fatalf("found=%v", found)
			}
			if scenario == "valid" {
				if err != nil || verifyFile(dst, pin.RawBytes, pin.RawSHA256) != nil {
					t.Fatalf("valid core rejected: %v", err)
				}
				return
			}
			if scenario == "absent" && err != nil {
				t.Fatal(err)
			}
			if found && ErrorCode(err) != "offline_core_invalid" {
				t.Fatalf("unexpected result: %v", err)
			}
			if _, e := os.Lstat(dst); !os.IsNotExist(e) {
				t.Fatal("unverified core published")
			}
		})
	}
}

func TestOfflineInstallFromDownload(t *testing.T) {
	e, _, fs, module := fixtureEngine(t)
	_, gz, pin := coreFixture()
	e.core = pin
	src := fs.Local(offlineCorePath)
	if err := os.MkdirAll(filepath.Dir(src), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, gz, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := e.Prepare(context.Background(), module)
	if err != nil || !r.RebootRequired || !r.Complete {
		t.Fatalf("offline prepare: %+v %v", r, err)
	}
	if err := verifyFile(src, pin.CompressedBytes, pin.CompressedSHA256); err != nil {
		t.Fatal("modified original download")
	}
	if err := verifyFile(fs.Local(module+"/core/mihomo"), pin.RawBytes, pin.RawSHA256); err != nil {
		t.Fatal(err)
	}
}
