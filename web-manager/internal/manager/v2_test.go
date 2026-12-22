package manager

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"u30pro/webmanager/internal/subscription"
)

func TestLegacyV12StateMigratesToRuleMode(t *testing.T) {
	m := testManager(t)
	legacy := `{"schema":1,"desiredEnabled":true,"selectedId":"Auto","nodes":[{"id":"n-1111111111111111","name":"Node 1","type":"vless"}]}`
	if err := atomicWrite(m.webPath("state.json"), []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := m.readState()
	if err != nil {
		t.Fatalf("legacy state rejected: %v", err)
	}
	if s.RoutingMode != ModeRule {
		t.Fatalf("want default rule mode, got %q", s.RoutingMode)
	}
}

func TestSubscriptionURLPort8443AndEffectivePort(t *testing.T) {
	u443, err := subscriptionURL("https://sub.example.com/path")
	if err != nil || effectiveSubPort(u443) != "443" {
		t.Fatalf("default 443 failed: %v", err)
	}
	uExp443, err := subscriptionURL("https://sub.example.com:443/path")
	if err != nil || effectiveSubPort(uExp443) != "443" {
		t.Fatalf("explicit 443 failed: %v", err)
	}
	u8443, err := subscriptionURL("https://sub.example.com:8443/api/v1/client/subscribe?token=abc")
	if err != nil || effectiveSubPort(u8443) != "8443" {
		t.Fatalf("8443 rejected or wrong port: %v %v", err, u8443)
	}
	for _, bad := range []string{"https://sub.example.com:8080/sub", "https://sub.example.com:80/sub", "http://sub.example.com:8443/sub"} {
		if _, err := subscriptionURL(bad); err == nil {
			t.Fatalf("unsafe URL accepted: %s", bad)
		}
	}
	for _, host := range []string{"localhost", "127.0.0.1", "192.168.0.1", "10.0.0.1", "ufi.ztedevice.com", "foo.local"} {
		if !forbiddenSubHost(host) {
			t.Fatalf("forbidden host accepted: %s", host)
		}
	}
	if forbiddenSubHost("sub.example.com") || forbiddenSubHost("1.1.1.1") {
		t.Fatal("valid public host rejected")
	}
}

func TestV2EncryptedActionsValidation(t *testing.T) {
	m := testManager(t)
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	nonce := base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	closeD := true
	if got, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: m.Now().UnixMilli(), Nonce: nonce, Action: "set-mode", Mode: ModeGlobal, CloseDirect: &closeD}), k, m.Now()); err != nil || got.Mode != ModeGlobal || got.CloseDirect == nil || !*got.CloseDirect {
		t.Fatalf("valid set-mode rejected: %v", err)
	}
	if _, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: m.Now().UnixMilli(), Nonce: nonce, Action: "set-mode", Mode: "direct"}), k, m.Now()); err == nil {
		t.Fatal("direct mode accepted")
	}
	en := false
	if got, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: m.Now().UnixMilli(), Nonce: nonce, Action: "set-wifi-ap", Enabled: &en}), k, m.Now()); err != nil || got.Enabled == nil || *got.Enabled {
		t.Fatalf("valid set-wifi-ap rejected: %v", err)
	}
	checkBase := fmt.Sprintf(`{"v":1,"issuedAt":%d,"nonce":"AAAAAAAAAAAAAAAAAAAAAA","action":"check-health"}`, m.Now().UnixMilli())
	if got, err := Decrypt(sealProbePlain(t, k, []byte(checkBase)), k, m.Now()); err != nil || got.Action != "check-health" {
		t.Fatalf("valid check-health rejected: %v", err)
	}
	if _, err := Decrypt(sealProbePlain(t, k, []byte(strings.TrimSuffix(checkBase, "}")+`,"url":"https://evil.example"}`)), k, m.Now()); err == nil {
		t.Fatal("check-health accepted extra field")
	}
}

func TestControllerSwitchModeEnforcesGlobalVPNAndSurgicalDirectClose(t *testing.T) {
	base := t.TempDir()
	globalCfg := filepath.Join(base, "config-global.yaml")
	var currentMode string = "rule"
	var globalNow string = "VPN"
	var closedIDs []string
	var flushed bool
	var selectedVPN string

	core := serveProbeController(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/configs":
			var body struct {
				Path string `json:"path"`
			}
			json.NewDecoder(r.Body).Decode(&body)
			if body.Path != globalCfg {
				t.Errorf("unexpected config path: %s", body.Path)
			}
			currentMode = "global"
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/configs":
			json.NewEncoder(w).Encode(map[string]string{"mode": currentMode})
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/VPN":
			var body struct {
				Name string `json:"name"`
			}
			json.NewDecoder(r.Body).Decode(&body)
			selectedVPN = body.Name
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/GLOBAL":
			json.NewEncoder(w).Encode(map[string]any{"now": globalNow, "all": []string{"VPN"}})
		case r.Method == http.MethodPost && r.URL.Path == "/cache/dns/flush":
			flushed = true
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/connections":
			w.Write([]byte(`{"connections":[{"id":"conn-direct-1","chains":["DIRECT"]},{"id":"conn-vpn-1","chains":["n-1111111111111111","VPN"]},{"id":"conn-direct-2","chains":["DIRECT"]}]}`))
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/connections/"):
			closedIDs = append(closedIDs, strings.TrimPrefix(r.URL.Path, "/connections/"))
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	})
	core.BaseDir = base

	closed, err := core.SwitchMode(context.Background(), globalCfg, ModeGlobal, "n-1111111111111111", true)
	if err != nil {
		t.Fatalf("SwitchMode failed: %v", err)
	}
	if closed != 2 || len(closedIDs) != 2 || closedIDs[0] != "conn-direct-1" || closedIDs[1] != "conn-direct-2" {
		t.Fatalf("surgical close mismatch: closed=%d ids=%v", closed, closedIDs)
	}
	if !flushed || selectedVPN != "n-1111111111111111" {
		t.Fatal("missing flush or selection reapply")
	}
}

func TestControllerSwitchModeFailsClosedIfGlobalStuckOnDirect(t *testing.T) {
	base := t.TempDir()
	globalCfg := filepath.Join(base, "config-global.yaml")
	putGlobalCalls := 0
	core := serveProbeController(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/configs":
			w.WriteHeader(204)
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/VPN":
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/GLOBAL":
			json.NewEncoder(w).Encode(map[string]any{"now": "DIRECT", "all": []string{"DIRECT", "VPN"}})
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/GLOBAL":
			putGlobalCalls++
			w.WriteHeader(204)
		default:
			w.WriteHeader(204)
		}
	})
	core.BaseDir = base
	_, err := core.SwitchMode(context.Background(), globalCfg, ModeGlobal, "Auto", true)
	if ErrorCode(err) != "mode_switch_failed" || putGlobalCalls != 1 {
		t.Fatalf("expected fail-closed on DIRECT GLOBAL: err=%v putCalls=%d", err, putGlobalCalls)
	}
}

func TestStatusSixStatesAndDegradedDetection(t *testing.T) {
	m, core, state, _ := setupUpdate(t)
	m.createKey()

	// 1. FAILED_BLOCKED
	atomicWrite(filepath.Join(m.Base, "state"), []byte("FAILED_BLOCKED\n"), 0600)
	core.running = false
	st, err := m.Status()
	if err != nil || st.State != "failed_blocked" {
		t.Fatalf("want failed_blocked, got %+v %v", st.State, err)
	}

	// 2. CHECK_REQUIRED
	atomicWrite(filepath.Join(m.Base, "state"), []byte("CHECK_REQUIRED\n"), 0600)
	st, _ = m.Status()
	if st.State != "check_required" {
		t.Fatalf("want check_required, got %s", st.State)
	}

	// 3. RUNNING -> DEGRADED via P0 global_direct_risk
	atomicWrite(filepath.Join(m.Base, "state"), []byte("RUNNING\n"), 0600)
	core.running = true
	core.mode = ModeGlobal
	core.globalNow = "DIRECT"
	state.RoutingMode = ModeGlobal
	m.writeState(state)
	st, _ = m.Status()
	if st.State != "degraded" || st.DegradedReason != "global_direct_risk" {
		t.Fatalf("want degraded(global_direct_risk), got %s (%s)", st.State, st.DegradedReason)
	}

	// 4. Clean global with VPN -> RUNNING
	core.globalNow = "VPN"
	st, _ = m.Status()
	if st.State != "running" || st.DegradedReason != "" {
		t.Fatalf("want running, got %s (%s)", st.State, st.DegradedReason)
	}

	// 5. check-health failure -> DEGRADED (exit_unreachable), then recovery -> RUNNING
	core.healthErr = true
	msg, err := m.performWithMessage(context.Background(), Request{Action: "check-health"})
	if err != nil || !strings.Contains(msg, "降级") {
		t.Fatalf("check-health failure path unexpected: %q %v", msg, err)
	}
	st, _ = m.Status()
	if st.State != "degraded" || st.DegradedReason != "exit_unreachable" || st.HealthCheckedAt == "" {
		t.Fatalf("want degraded(exit_unreachable), got %s (%s)", st.State, st.DegradedReason)
	}
	core.healthErr = false
	msg, err = m.performWithMessage(context.Background(), Request{Action: "check-health"})
	if err != nil || !strings.Contains(msg, "正常") {
		t.Fatalf("check-health recovery unexpected: %q %v", msg, err)
	}
	st, _ = m.Status()
	if st.State != "running" || st.DegradedReason != "" {
		t.Fatalf("want running after recovery, got %s (%s)", st.State, st.DegradedReason)
	}
}

func TestSetModePersistsAndRollsBackOnFailure(t *testing.T) {
	m, core, _, _ := setupUpdate(t)
	if err := m.perform(context.Background(), Request{Action: "set-mode", Mode: ModeGlobal}); err != nil {
		t.Fatalf("set-mode global failed: %v", err)
	}
	if core.switches != 1 || core.mode != ModeGlobal || !core.lastCloseD {
		t.Fatalf("core did not switch properly: %+v", core)
	}
	modeFile, _ := os.ReadFile(m.webPath("routing-mode"))
	if strings.TrimSpace(string(modeFile)) != ModeGlobal {
		t.Fatalf("routing-mode file not updated: %q", string(modeFile))
	}

	// Failure must rollback routing-mode file & preserve previous state
	core.failSwitch = true
	if err := m.perform(context.Background(), Request{Action: "set-mode", Mode: ModeRule}); ErrorCode(err) != "mode_switch_failed" {
		t.Fatalf("expected mode_switch_failed, got %v", err)
	}
	modeFile, _ = os.ReadFile(m.webPath("routing-mode"))
	s, _ := m.readState()
	if strings.TrimSpace(string(modeFile)) != ModeGlobal || s.RoutingMode != ModeGlobal {
		t.Fatalf("failed mode switch did not rollback: file=%q state=%q", string(modeFile), s.RoutingMode)
	}
}

func TestProxyAwareSubscriptionUpdateWithDirectFallback(t *testing.T) {
	m, _, s, _ := setupUpdate(t)
	proxyCalls, directCalls := 0, 0
	m.FetchProxy = func(_ context.Context, raw, proxyAddr string) ([]byte, error) {
		proxyCalls++
		if proxyAddr != "http://127.0.0.1:17890" {
			t.Fatalf("unexpected proxy addr: %s", proxyAddr)
		}
		return nil, fail("download_failed")
	}
	m.Fetch = func(_ context.Context, raw string) ([]byte, error) {
		directCalls++
		return []byte(`proxies: [{name: fallback, type: vless, server: fb.example.com, port: 443, uuid: 00000000-0000-0000-0000-000000000003}]`), nil
	}
	if err := m.update(context.Background(), "https://sub.example.com:8443/sub", s); err != nil {
		t.Fatalf("proxy->direct fallback failed: %v", err)
	}
	if proxyCalls != 1 || directCalls != 1 {
		t.Fatalf("expected 1 proxy + 1 direct call, got proxy=%d direct=%d", proxyCalls, directCalls)
	}
}

func TestPerModeNodeMemory(t *testing.T) {
	m := testManager(t)
	const a, b = "n-1111111111111111", "n-2222222222222222"
	nodes := []subscription.Node{{ID: a, Name: "Example A"}, {ID: b, Name: "Example B"}}
	s := State{Schema: 1, DesiredEnabled: true, RoutingMode: ModeRule, SelectedID: a, Nodes: nodes}
	if err := m.writeState(s); err != nil {
		t.Fatal(err)
	}
	if err := atomicWrite(m.providerPath(), []byte("proxies: [{name: example, type: vless, server: example.com, port: 443, uuid: 00000000-0000-0000-0000-000000000001}]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	core := &fakeCore{m: m, running: true, mode: ModeRule, selected: a}
	m.Core = core
	switchMode := func(mode, want string) {
		t.Helper()
		if err := m.perform(context.Background(), Request{Action: "set-mode", Mode: mode}); err != nil || core.selected != want {
			t.Fatalf("switch to %s got sel=%q want=%q err=%v", mode, core.selected, want, err)
		}
	}
	switchMode(ModeGlobal, a)
	if err := m.perform(context.Background(), Request{Action: "select", ID: b}); err != nil {
		t.Fatal(err)
	}
	switchMode(ModeRule, a)
	switchMode(ModeGlobal, b)
	s.GlobalSelectedID = "n-3333333333333333"
	if resolveNodeForMode(s, ModeGlobal) != a {
		t.Fatal("unavailable remembered node must keep current choice")
	}
	s.GlobalSelectedID = "Auto"
	if resolveNodeForMode(s, ModeGlobal) != "Auto" {
		t.Fatal("explicit automatic selection must be preserved")
	}
}

func TestSetModeFullLiveRollbackWhenMidFlightStepFails(t *testing.T) {
	m := testManager(t)
	raw := []byte(`proxies:
  - {name: Node A, type: vless, server: 198.51.100.11, port: 443, uuid: 00000000-0000-0000-0000-000000000011}
  - {name: Node B, type: vless, server: 198.51.100.12, port: 443, uuid: 00000000-0000-0000-0000-000000000012}
`)
	norm, err := subscription.Normalize(raw)
	if err != nil {
		t.Fatal(err)
	}
	idA, idB := norm.Nodes[0].ID, norm.Nodes[1].ID
	s := State{Schema: 1, DesiredEnabled: true, RoutingMode: ModeGlobal, SelectedID: idA, GlobalSelectedID: idA, RuleSelectedID: idB, Nodes: norm.Nodes, HealthCheckedAt: "2026-12-12T00:00:00Z"}
	m.writeState(s)
	m.syncModeFile(ModeGlobal)
	atomicWrite(m.providerPath(), norm.Provider, 0600)

	// Simulate real Mihomo where PUT /configs switches live mode to "rule", then PUT /proxies/VPN fails for idB!
	liveMode := ModeGlobal
	liveSelected := idA
	ruleCfg := filepath.Join(m.Base, "config-rule.yaml")
	globalCfg := filepath.Join(m.Base, "config-global.yaml")
	core := serveProbeController(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/configs":
			json.NewEncoder(w).Encode(map[string]string{"mode": liveMode})
		case r.Method == http.MethodPut && r.URL.Path == "/configs":
			var body struct{ Path string }
			json.NewDecoder(r.Body).Decode(&body)
			if body.Path == ruleCfg {
				liveMode = ModeRule
			} else if body.Path == globalCfg {
				liveMode = ModeGlobal
			}
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/VPN":
			json.NewEncoder(w).Encode(map[string]any{"now": liveSelected, "all": []string{"Auto", idA, idB}})
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/Auto":
			json.NewEncoder(w).Encode(map[string]any{"now": idA, "all": []string{idA, idB}})
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/GLOBAL":
			json.NewEncoder(w).Encode(map[string]any{"now": "VPN", "all": []string{"VPN"}})
		case r.Method == http.MethodGet && r.URL.Path == "/providers/proxies/Subscription":
			json.NewEncoder(w).Encode(map[string]any{"proxies": []map[string]any{{"name": idA, "alive": true}, {"name": idB, "alive": true}}})
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/VPN":
			var body struct{ Name string }
			json.NewDecoder(r.Body).Decode(&body)
			if body.Name == idB {
				w.WriteHeader(500) // Fail mid-flight after config-rule.yaml already loaded!
				return
			}
			liveSelected = body.Name
			w.WriteHeader(204)
		case r.Method == http.MethodPost && r.URL.Path == "/cache/dns/flush":
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/connections":
			w.Write([]byte(`{"connections":[]}`))
		default:
			w.WriteHeader(404)
		}
	})
	core.BaseDir = m.Base
	m.Core = core

	if err := m.perform(context.Background(), Request{Action: "set-mode", Mode: ModeRule}); ErrorCode(err) != "mode_switch_failed" {
		t.Fatalf("expected mode_switch_failed, got %v", err)
	}
	if liveMode != ModeGlobal || liveSelected != idA {
		t.Fatalf("live Mihomo was NOT rolled back! liveMode=%q liveSelected=%q", liveMode, liveSelected)
	}
	modeFile, _ := os.ReadFile(m.webPath("routing-mode"))
	gotState, _ := m.readState()
	if strings.TrimSpace(string(modeFile)) != ModeGlobal || gotState.RoutingMode != ModeGlobal {
		t.Fatalf("persisted state drifted: file=%q state=%q", string(modeFile), gotState.RoutingMode)
	}

	// Also test rollback succeeds using independent context even when caller ctx is canceled mid-switch
	reqCtx, cancelReq := context.WithCancel(context.Background())
	var cancelOnce sync.Once
	core2 := serveProbeController(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/configs":
			json.NewEncoder(w).Encode(map[string]string{"mode": liveMode})
		case r.Method == http.MethodPut && r.URL.Path == "/configs":
			var body struct{ Path string }
			json.NewDecoder(r.Body).Decode(&body)
			if body.Path == ruleCfg {
				liveMode = ModeRule
				cancelOnce.Do(cancelReq)
			} else if body.Path == globalCfg {
				liveMode = ModeGlobal
			}
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/VPN":
			json.NewEncoder(w).Encode(map[string]any{"now": liveSelected, "all": []string{"Auto", idA, idB}})
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/Auto":
			json.NewEncoder(w).Encode(map[string]any{"now": idA, "all": []string{idA, idB}})
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/GLOBAL":
			json.NewEncoder(w).Encode(map[string]any{"now": "VPN", "all": []string{"VPN"}})
		case r.Method == http.MethodGet && r.URL.Path == "/providers/proxies/Subscription":
			json.NewEncoder(w).Encode(map[string]any{"proxies": []map[string]any{{"name": idA, "alive": true}, {"name": idB, "alive": true}}})
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/VPN":
			var body struct{ Name string }
			json.NewDecoder(r.Body).Decode(&body)
			liveSelected = body.Name
			w.WriteHeader(204)
		case r.Method == http.MethodPost && r.URL.Path == "/cache/dns/flush":
			w.WriteHeader(204)
		case r.Method == http.MethodGet && r.URL.Path == "/connections":
			w.Write([]byte(`{"connections":[]}`))
		default:
			w.WriteHeader(404)
		}
	})
	core2.BaseDir = m.Base
	m.Core = core2
	if err := m.perform(reqCtx, Request{Action: "set-mode", Mode: ModeRule}); ErrorCode(err) != "mode_switch_failed" {
		t.Fatalf("expected mode_switch_failed on canceled ctx, got %v", err)
	}
	if liveMode != ModeGlobal {
		t.Fatalf("rollback with independent ctx failed after caller cancel: liveMode=%q", liveMode)
	}

	// Also verify selecting a different node clears stale HealthCheckedAt
	m.Core = core
	if err := m.perform(context.Background(), Request{Action: "select", ID: "Auto"}); err != nil {
		t.Fatalf("select Auto failed: %v", err)
	}
	gotState, _ = m.readState()
	if gotState.HealthCheckedAt != "" {
		t.Fatalf("select left stale HealthCheckedAt: %q", gotState.HealthCheckedAt)
	}
}

func TestGlobalModeSubscriptionUpdateNeverFallsBackToDirect(t *testing.T) {
	m, _, s, _ := setupUpdate(t)
	s.RoutingMode = ModeGlobal
	proxyCalls, directCalls := 0, 0
	m.FetchProxy = func(_ context.Context, raw, proxyAddr string) ([]byte, error) {
		proxyCalls++
		return nil, fail("download_failed")
	}
	m.Fetch = func(_ context.Context, raw string) ([]byte, error) {
		directCalls++
		return []byte(`proxies: [{name: leak, type: vless, server: leak.example.com, port: 443, uuid: 00000000-0000-0000-0000-000000000009}]`), nil
	}
	if err := m.update(context.Background(), "https://sub.example.com:8443/sub", s); ErrorCode(err) != "download_failed" {
		t.Fatalf("expected download_failed in global mode, got %v", err)
	}
	if proxyCalls != 1 || directCalls != 0 {
		t.Fatalf("global mode leaked direct subscription fetch! proxy=%d direct=%d", proxyCalls, directCalls)
	}
}
