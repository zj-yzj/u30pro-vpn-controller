package manager

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"u30pro/webmanager/internal/subscription"
)

const v130Example = `proxies:
  - {name: Entry, type: http, server: a.example.com, port: 443}
  - {name: Exit, type: http, server: b.example.com, port: 443, dialer-proxy: Entry}`

func configuredV130(t *testing.T) (*Manager, State) {
	t.Helper()
	m := testManager(t)
	if err := m.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	result, err := subscription.Normalize([]byte(v130Example))
	if err != nil {
		t.Fatal(err)
	}
	s := State{
		Schema: 1, SelectedID: result.Nodes[1].ID, Nodes: result.Nodes,
		SubscriptionURL: "https://example.com:443/sub?demo=value&lang=en",
		UpdatedAt:       "2026-01-02T03:04:05Z",
	}
	if err := atomicWrite(m.providerPath(), result.Provider, 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.writeState(s); err != nil {
		t.Fatal(err)
	}
	return m, s
}

func TestMigrateV130PreservesSelectionIdentityAndSubscription(t *testing.T) {
	old, state := configuredV130(t)
	nonce := "AAAAAAAAAAAAAAAAAAAAAA"
	if err := old.rememberNonce(nonce); err != nil {
		t.Fatal(err)
	}
	job := jobDisk{Job: Job{ID: strings.Repeat("a", 32), Status: "succeeded", Kind: "set-enabled"}}
	if err := old.writeJob(job); err != nil {
		t.Fatal(err)
	}
	if err := atomicWrite(filepath.Join(old.Base, "cache", "cache.db"), []byte("obsolete"), 0600); err != nil {
		t.Fatal(err)
	}
	before := bootstrapSnapshot(t, old)
	if err := old.ValidateV130(); err != nil {
		t.Fatal(err)
	}
	m := testManager(t)
	m.Core = bootstrapNoCore{t}
	m.Control = func(context.Context, string) error { t.Fatal("migration controlled networking"); return nil }
	m.Fetch = func(context.Context, string) ([]byte, error) {
		t.Fatal("migration fetched a subscription")
		return nil, nil
	}
	if err := m.MigrateV130(old.Base); err != nil {
		t.Fatal(err)
	}
	if err := m.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	if err := m.Boot(); err != nil {
		t.Fatal(err)
	}
	assertBootstrapUnchanged(t, old, before)
	if !bytes.Equal(bootstrapBytes(t, m.providerPath()), before[old.providerPath()]) ||
		!bytes.Equal(bootstrapBytes(t, m.webPath("private-key.pem")), before[old.webPath("private-key.pem")]) ||
		!bytes.Equal(bootstrapBytes(t, m.webPath("nonces.json")), bootstrapBytes(t, old.webPath("nonces.json"))) {
		t.Fatal("provider, identity or nonce history changed")
	}
	if ErrorCode(m.rememberNonce(nonce)) != "replayed_request" {
		t.Fatal("replay window lost")
	}
	for _, p := range []string{m.webPath("job.json"), filepath.Join(m.Base, "cache", "cache.db")} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatal("carried obsolete cache or job into new runtime")
		}
	}
	state.RoutingMode, state.RuleSelectedID, state.GlobalSelectedID = ModeGlobal, state.SelectedID, state.SelectedID
	want, _ := json.Marshal(state)
	if !bytes.Equal(bootstrapBytes(t, m.webPath("state.json")), want) ||
		string(bootstrapBytes(t, m.webPath("routing-mode"))) != "global\n" {
		t.Fatal("lost user settings or changed legacy MATCH,VPN behavior")
	}
	m.Core = nil
	status, err := m.Status()
	if err != nil || status.DesiredEnabled || status.Subscription.Host != "example.com" ||
		status.Subscription.NodeCount != 2 || status.SelectedID != state.SelectedID || status.Nodes[1].Name != "Exit" {
		t.Fatal("migrated state unavailable to UI")
	}
	public, _ := json.Marshal(status)
	if bytes.Contains(public, []byte("demo=value")) || bytes.Contains(public, []byte("a.example.com")) {
		t.Fatal("migration exposed provider data")
	}
	for _, r := range []Request{{Action: "set-mode", Mode: ModeRule}, {Action: "select", ID: "Auto"}, {Action: "set-mode", Mode: ModeGlobal}} {
		if err := m.perform(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	m.Fetch = func(_ context.Context, target string) ([]byte, error) {
		if target != state.SubscriptionURL {
			t.Fatal("saved URL changed")
		}
		return []byte(v130Example), nil
	}
	m.Validate = func(context.Context, []map[string]any) error { return nil }
	if err := m.perform(context.Background(), Request{Action: "update-subscription"}); err != nil {
		t.Fatal(err)
	}
	s, err := m.readState()
	if err != nil || s.SelectedID != state.SelectedID || s.RuleSelectedID != "Auto" || s.DesiredEnabled {
		t.Fatal("migrated selection lost after mode switch or subscription refresh")
	}
	core := &fakeCore{m: m, running: true, mode: ModeGlobal}
	m.Core = core
	m.Control = func(context.Context, string) error { return nil }
	enabled := true
	if err := m.perform(context.Background(), Request{Action: "set-enabled", Enabled: &enabled}); err != nil || core.selected != state.SelectedID {
		t.Fatal("first manual start did not restore selection")
	}
}

func TestMigrateV130EmptyAndResume(t *testing.T) {
	old := testManager(t)
	if err := old.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	if string(bootstrapBytes(t, old.webPath("state.json"))) != `{"schema":1,"desiredEnabled":false,"selectedId":"Auto","nodes":[]}` {
		t.Fatal("unexpected empty v1.3.0 fixture")
	}
	m := testManager(t)
	if err := atomicWrite(m.webPath("private-key.pem"), bootstrapBytes(t, old.webPath("private-key.pem")), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.MigrateV130(old.Base); err != nil {
		t.Fatal(err)
	}
	staged := bootstrapSnapshot(t, m)
	if err := m.MigrateV130(old.Base); err != nil {
		t.Fatal(err)
	}
	if err := m.VerifyV130(old.Base); err != nil {
		t.Fatal(err)
	}
	assertBootstrapUnchanged(t, m, staged)
	s, err := m.readState()
	if err != nil || s.DesiredEnabled || s.SelectedID != "Auto" || s.RoutingMode != ModeGlobal || s.SubscriptionURL != "" || len(s.Nodes) != 0 {
		t.Fatal("unexpected migrated empty state")
	}
	if _, err := os.Lstat(m.webPath("nonces.json")); !os.IsNotExist(err) {
		t.Fatal("unexpected nonce history")
	}
}

func TestMigrateV130PublishedVerificationIsReadOnly(t *testing.T) {
	old, _ := configuredV130(t)
	if err := old.rememberNonce("AAAAAAAAAAAAAAAAAAAAAA"); err != nil {
		t.Fatal(err)
	}
	before := bootstrapSnapshot(t, old)
	m := testManager(t)
	if err := m.VerifyV130(old.Base); err == nil || len(bootstrapSnapshot(t, m)) != 0 {
		t.Fatal("verification accepted or initialized empty destination")
	}
	if err := m.MigrateV130(old.Base); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"manager.lock", ".webctl-12345", ".u30setup-98765"} {
		if err := atomicWrite(m.webPath(name), []byte{}, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.VerifyV130(old.Base); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{m.webPath("state.json"), m.webPath("private-key.pem"), m.webPath("routing-mode"), m.webPath("nonces.json"), m.providerPath()} {
		original := bootstrapBytes(t, path)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if m.VerifyV130(old.Base) == nil {
			t.Fatalf("missing %s accepted", filepath.Base(path))
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("verification created a missing file")
		}
		other := bytes.Repeat([]byte("x"), len(original))
		if err := atomicWrite(path, other, 0600); err != nil {
			t.Fatal(err)
		}
		if m.VerifyV130(old.Base) == nil || !bytes.Equal(bootstrapBytes(t, path), other) {
			t.Fatalf("verification accepted or replaced differing %s", filepath.Base(path))
		}
		if err := atomicWrite(path, original, 0600); err != nil {
			t.Fatal(err)
		}
	}
	assertBootstrapUnchanged(t, old, before)
}

func TestMigrateV130RejectsInvalidSourceBeforeWriting(t *testing.T) {
	valid, state := configuredV130(t)
	files := bootstrapSnapshot(t, valid)
	raw := string(files[valid.webPath("state.json")])
	provider := string(files[valid.providerPath()])
	for _, tc := range []struct{ name, path, content string }{
		{"enabled", "web/state.json", strings.Replace(raw, "false", "true", 1)},
		{"missing desired", "web/state.json", strings.Replace(raw, `"desiredEnabled":false,`, "", 1)},
		{"duplicate desired", "web/state.json", strings.Replace(raw, `"desiredEnabled":`, `"desiredEnabled":true,"desiredEnabled":`, 1)},
		{"new state", "web/state.json", strings.Replace(raw, `"selectedId":`, `"routingMode":"rule","selectedId":`, 1)},
		{"missing selection", "web/state.json", strings.Replace(raw, state.SelectedID, "n-aaaaaaaaaaaaaaaa", 1)},
		{"insecure URL", "web/state.json", strings.Replace(raw, "https:", "http:", 1)},
		{"missing key", "web/private-key.pem", ""},
		{"invalid key", "web/private-key.pem", "invalid"},
		{"key with extra data", "web/private-key.pem", string(files[valid.webPath("private-key.pem")]) + "extra"},
		{"invalid nonces", "web/nonces.json", "{"},
		{"invalid nonce", "web/nonces.json", `[{"nonce":"invalid","at":123}]`},
		{"queued request", "web/job-request.json", "{}"},
		{"unfinished transaction", "web/txn-journal.json", "{}"},
		{"stale transaction file", "web/txn-new-state.json", "{}"},
		{"running", "web/job.json", `{"id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","status":"running"}`},
		{"missing provider", "cache/provider.yaml", ""},
		{"tampered provider", "cache/provider.yaml", strings.Replace(provider, "a.example.com", "c.example.com", 1)},
		{"mismatched nodes", "cache/provider.yaml", emptyProvider},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old, m := testManager(t), testManager(t)
			for path, b := range files {
				rel, err := filepath.Rel(valid.Base, path)
				if err != nil {
					t.Fatal(err)
				}
				if filepath.ToSlash(rel) != tc.path {
					if err := atomicWrite(filepath.Join(old.Base, rel), b, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.content != "" {
				if err := atomicWrite(filepath.Join(old.Base, tc.path), []byte(tc.content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := bootstrapSnapshot(t, old)
			if old.ValidateV130() == nil || m.MigrateV130(old.Base) == nil {
				t.Fatal("accepted unsupported source")
			}
			assertBootstrapUnchanged(t, old, before)
			for _, dir := range []string{"cache", "web"} {
				if entries, err := os.ReadDir(filepath.Join(m.Base, dir)); err != nil || len(entries) != 0 {
					t.Fatal("failed migration left files in staging")
				}
			}
		})
	}
}

func TestMigrateV130RejectsForeignDestinationsAndUnsafePaths(t *testing.T) {
	old, _ := configuredV130(t)
	before := bootstrapSnapshot(t, old)
	if err := old.MigrateV130(old.Base); err == nil {
		t.Fatal("in-place rewrite accepted")
	}
	m := testManager(t)
	if err := atomicWrite(m.webPath("state.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := bootstrapSnapshot(t, m)
	if err := m.MigrateV130(old.Base); err == nil {
		t.Fatal("foreign destination state accepted")
	}
	assertBootstrapUnchanged(t, m, stage)
	assertBootstrapUnchanged(t, old, before)
	t.Run("pending destination transaction", func(t *testing.T) {
		dest := testManager(t)
		if err := atomicWrite(dest.txPath("journal.json"), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		if dest.MigrateV130(old.Base) == nil || len(bootstrapSnapshot(t, dest)) != 0 {
			t.Fatal("accepted pending destination transaction")
		}
	})
	t.Run("symlinks", func(t *testing.T) {
		dest := testManager(t)
		if err := os.Symlink(old.providerPath(), dest.providerPath()); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if dest.MigrateV130(old.Base) == nil {
			t.Fatal("accepted symlink")
		}
		assertBootstrapUnchanged(t, old, before)
		bad, _ := configuredV130(t)
		if err := os.Remove(bad.providerPath()); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(old.providerPath(), bad.providerPath()); err != nil {
			t.Fatal(err)
		}
		if bad.ValidateV130() == nil || testManager(t).MigrateV130(bad.Base) == nil {
			t.Fatal("accepted symlinked source provider")
		}
	})
	if runtime.GOOS == "linux" && os.Geteuid() == 0 {
		if err := os.Chmod(old.Base, 0700); err != nil {
			t.Fatal(err)
		}
		old.Test = false
		if err := old.ValidateV130(); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(old.providerPath(), 0644); err != nil {
			t.Fatal(err)
		}
		if ErrorCode(old.ValidateV130()) != "insecure_storage" {
			t.Fatal("accepted world-readable provider")
		}
	}
}
