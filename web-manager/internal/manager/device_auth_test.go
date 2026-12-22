package manager

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDevicePasswordLocalLifecycle(t *testing.T) {
	m := testManager(t)
	if err := m.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	k, err := m.privateKey()
	if err != nil {
		t.Fatal(err)
	}
	const sample = " 短语-é space "
	var counter byte
	queue := func(text string) string {
		counter++
		nonce := make([]byte, 16)
		nonce[0] = counter
		raw, e := json.Marshal(map[string]any{"v": 1, "nonce": base64.RawURLEncoding.EncodeToString(nonce), "issuedAt": m.Now().UnixMilli(), "action": "set-device-password", "password": text})
		if e != nil {
			t.Fatal(e)
		}
		return sealProbePlain(t, k, raw)
	}
	check := func(configured bool) {
		t.Helper()
		s, err := m.Status()
		if err != nil || s.Device == nil || s.Device.WifiControlConfigured != configured {
			t.Fatalf("expected configured=%t, err=%v", configured, err)
		}
		raw, _ := json.Marshal(s)
		if strings.Contains(string(raw), sample) || strings.Contains(string(raw), zteUpperSHA256(sample)) {
			t.Fatal("credential in status")
		}
		if _, err = os.Lstat(m.webPath("job-request.json")); !os.IsNotExist(err) {
			t.Fatal("unexpected password worker request")
		}
		files, err := os.ReadDir(m.webPath("."))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			b, err := os.ReadFile(m.webPath(f.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), sample) || (f.Name() != "zte-web-auth" && strings.Contains(string(b), zteUpperSHA256(sample))) {
				t.Fatal("credential in unrelated manager storage")
			}
		}
	}
	check(false)
	encoded := queue(sample)
	reply, err := m.Queue(encoded)
	if err != nil || !reply.OK || reply.Job.Status != "succeeded" || reply.Job.Kind != "set-device-password" {
		t.Fatalf("credential was not saved: %v", err)
	}
	if _, err = m.Queue(encoded); ErrorCode(err) != "replayed_request" {
		t.Fatal("replayed credential request")
	}
	check(true)
	first, err := m.deviceAuth()
	if err != nil || first != zteUpperSHA256(sample) {
		t.Fatal("digest must preserve user input, including spaces")
	}
	if runtime.GOOS != "windows" {
		if f, e := os.Stat(m.webPath("zte-web-auth")); e != nil || f.Mode().Perm() != 0600 {
			t.Fatal("credential mode")
		}
	}
	for _, extra := range []string{"", `,"password":null`, `,"password":"","password":""`, `,"password":"","mode":null`, `,"password":"\n"`} {
		payload := `{"v":1,"action":"set-device-password","nonce":"AAAAAAAAAAAAAAAAAAAAAA","issuedAt":1800000000000` + extra + `}`
		if _, err := m.Queue(sealProbePlain(t, k, []byte(payload))); ErrorCode(err) != "invalid_request" {
			t.Fatalf("unsafe password request: %v", err)
		}
	}
	if _, err = m.Queue(queue(strings.Repeat("字", 86))); ErrorCode(err) != "invalid_request" {
		t.Fatal("accepted >256 bytes")
	}
	check(true)
	if _, err = m.Queue(queue("")); err != nil {
		t.Fatal(err)
	}
	check(false)
	if _, err = m.deviceAuth(); ErrorCode(err) != "wifi_password_required" {
		t.Fatal("clear should remove local credential")
	}
	if _, err = m.Queue(queue("")); err != nil {
		t.Fatal("clear must be idempotent")
	}
	if err = atomicWrite(m.webPath("zte-web-auth"), []byte(strings.Repeat("x", 64)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = m.deviceAuth(); ErrorCode(err) != "insecure_storage" {
		t.Fatal("invalid digest used")
	}
	check(false)
}

func TestCredentialJobsRetainOnlyTheValidatedEnvelope(t *testing.T) {
	m := testManager(t)
	if err := m.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	key, err := m.privateKey()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Request{
		{Action: "wifi-connect", SSID: "Example", Security: "wpa2", Password: "test-only-secret"},
		{Action: "update-subscription", URL: "https://example.com/test-only-secret"},
	} {
		r.V = 1
		r.Nonce = "AAAAAAAAAAAAAAAAAAAAAA"
		r.IssuedAt = m.Now().UnixMilli()
		encoded := seal(t, key, r)
		job := jobDisk{Job: Job{Kind: r.Action}, CreatedAt: r.IssuedAt}
		payload, err := storeWorkerPayload(&job, r, encoded)
		if err != nil || strings.Contains(string(payload), "test-only-secret") || !strings.Contains(string(payload), encoded) {
			t.Fatal("sensitive worker payload in plaintext")
		}
		decoded, err := m.workerPayload(job, payload)
		if err != nil || decoded.Password != r.Password || decoded.URL != r.URL {
			t.Fatal("worker could not read encrypted request")
		}
		other, _ := json.Marshal(seal(t, key, r))
		if _, err := m.workerPayload(job, other); err == nil {
			t.Fatal("worker accepted swapped envelope")
		}
	}
}

func TestStationResourcePreflight(t *testing.T) {
	origOutput, origIpt := staToolOutput, staIptablesOutput
	t.Cleanup(func() { staToolOutput, staIptablesOutput = origOutput, origIpt })
	for _, tc := range []struct{ rules, routes, chain, want string }{
		{"", "", "", ""},
		{"9501: from all lookup main", "", "", "wifi_network_conflict"},
		{"9500: from all lookup 123", "", "", "wifi_network_conflict"},
		{"9320: from all lookup 20132", "", "", "wifi_network_conflict"},
		{"", "default dev wlan0 table 20132", "", "wifi_network_conflict"},
		{"", "", "-N U30STA_DNS_OUT", "wifi_network_conflict"},
		{"", "", "-A INPUT -j U30STA6_INPUT", "wifi_network_conflict"},
		{"", "", "-N U30STA_INPUT_OTHER", ""},
	} {
		staToolOutput = func(_ context.Context, _ time.Duration, _ string, args ...string) ([]byte, error) {
			if args[1] == "rule" {
				return []byte("0: from all lookup local\n" + tc.rules), nil
			}
			return []byte(tc.routes), nil
		}
		staIptablesOutput = func(context.Context, string, ...string) ([]byte, error) {
			return []byte("-P INPUT ACCEPT\n" + tc.chain), nil
		}
		err := checkStaResources(context.Background())
		if (tc.want == "" && err != nil) || (tc.want != "" && ErrorCode(err) != tc.want) {
			t.Fatalf("unexpected preflight result %v, expected %q", err, tc.want)
		}
	}
}

func TestStaPreflightAndRestore(t *testing.T) {
	origAuth, origNet, origBridge, origSwitch := wifiApAuth, wifiApNetUp, staWlanInBridge, wifiApSwitchFn
	origPrepare, origDisable, origIpt, origRun, origAPBridge := staPrepare, staDisableFn, staIptablesOutput, staToolRun, wifiApInBridge
	t.Cleanup(func() {
		wifiApAuth, wifiApNetUp, staWlanInBridge, wifiApSwitchFn = origAuth, origNet, origBridge, origSwitch
		staPrepare, staDisableFn, staIptablesOutput, staToolRun, wifiApInBridge = origPrepare, origDisable, origIpt, origRun, origAPBridge
	})
	switches, disables := 0, 0
	apOn := true
	wifiApNetUp = func(name string) (bool, bool) { return name != "wlan0" || apOn, true }
	staWlanInBridge = func() bool { return apOn }
	wifiApInBridge = func() bool { return true }
	wifiApSwitchFn = func(_ context.Context, enabled bool) error { switches++; apOn = enabled; return nil }
	staDisableFn = func(context.Context) error { disables++; return nil }
	m := testManager(t)
	wifiApAuth = m.deviceAuth
	ctx := context.Background()
	if _, err := enterWifiSTAMode(ctx); ErrorCode(err) != "wifi_password_required" {
		t.Fatal("missing credential not reported")
	}
	if _, err := switchUplink(ctx, UplinkCellular, true); ErrorCode(err) != "wifi_password_required" {
		t.Fatal("missing credential should not tear down station")
	}
	if err := m.saveDevicePassword("test-only"); err != nil {
		t.Fatal(err)
	}
	staPrepare = func(context.Context) error { return fail("wifi_sta_unsupported") }
	if _, err := enterWifiSTAMode(ctx); ErrorCode(err) != "wifi_sta_unsupported" || switches != 0 || disables != 0 {
		t.Fatal("unsupported station modified radio")
	}
	staPrepare = func(context.Context) error { return nil }
	staToolRun = func(context.Context, time.Duration, string, ...string) error { return nil }
	staIptablesOutput = func(context.Context, string, ...string) ([]byte, error) { return nil, context.Canceled }
	if _, err := enterWifiSTAMode(ctx); ErrorCode(err) != "wifi_sta_failed" || switches != 2 || !apOn || disables != 1 {
		t.Fatalf("failed to restore previously running AP: %v %d %t %d", err, switches, apOn, disables)
	}
	staDisableFn = func(context.Context) error { return fail("wifi_sta_failed") }
	if _, err := enterWifiSTAMode(ctx); ErrorCode(err) != "rollback_failed" || apOn {
		t.Fatal("unsafe re-bridging after unverified station teardown")
	}
}
