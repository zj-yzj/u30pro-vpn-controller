package manager

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestWifiStatusScanSavedAndRouteParsers(t *testing.T) {
	st, ssid, ip := parseWpaStatus("bssid=02:00:00:00:00:01\nssid=Campus\\x205G\\x20\\xe6\\xa0\\xa1\\xe5\\x9b\\xad\nwpa_state=COMPLETED\nip_address=198.51.100.4\n")
	if st != "COMPLETED" || ssid != "Campus 5G 校园" || ip != "198.51.100.4" {
		t.Fatalf("wpa status parse wrong: %q %q %q", st, ssid, ip)
	}
	if rssi := parseWpaSignalPoll("RSSI=-54\nLINKSPEED=866\n"); rssi == nil || *rssi != -54 {
		t.Fatalf("signal poll parse wrong: %v", rssi)
	}

	scanRaw := strings.Join([]string{
		"bssid / frequency / signal level / flags / ssid",
		"02:00:00:00:00:02\t5180\t-62\t[WPA2-PSK-CCMP][RSN-PSK+SAE-CCMP][ESS]\tCampus Net",
		"02:00:00:00:00:03\t2437\t-48\t[WPA2-PSK-CCMP][ESS]\tCampus Net",
		"02:00:00:00:00:04\t5745\t-55\t[RSN-SAE-CCMP][ESS]\t\\xe6\\xa0\\xa1\\xe5\\x9b\\xad 5G",
		"02:00:00:00:00:05\t2412\t-70\t[ESS]\tHotel Free",
		"02:00:00:00:00:06\t5220\t-45\t[WPA2-EAP-CCMP][ESS]\tCampus-Example",
		"02:00:00:00:00:07\t5200\t-40\t[WPA2-PSK-CCMP][ESS]\t",
	}, "\n")
	items := parseWpaScanResults(scanRaw)
	if len(items) != 4 {
		t.Fatalf("expected 4 deduped visible networks, got %d: %+v", len(items), items)
	}
	if items[0].SSID != "Campus-Example" || items[0].RSSI != -45 || items[0].Security != "eap" {
		t.Fatalf("item[0] mismatch: %+v", items[0])
	}
	if items[1].SSID != "Campus Net" || items[1].RSSI != -48 || items[1].Security != "wpa2" {
		t.Fatalf("item[1] mismatch: %+v", items[1])
	}
	if items[2].SSID != "校园 5G" || items[2].Security != "wpa3" {
		t.Fatalf("item[2] mismatch: %+v", items[2])
	}
	if items[3].SSID != "Hotel Free" || items[3].Security != "open" {
		t.Fatalf("item[3] mismatch: %+v", items[3])
	}

	savedRaw := "network id / ssid / bssid / flags\n0\tCampus Net\tany\t[CURRENT]\n3\t\\xe6\\xa0\\xa1\\xe5\\x9b\\xad 5G\tany\t\n"
	saved := parseWpaSavedNetworks(savedRaw)
	if len(saved) != 2 || saved[0].ID != 0 || saved[0].SSID != "Campus Net" || saved[0].Security != "current" || saved[1].ID != 3 || saved[1].SSID != "校园 5G" {
		t.Fatalf("saved networks mismatch: %+v", saved)
	}

	lease, ok := parseLeaseEnv("ip=198.51.100.4\nsubnet=255.255.255.240\nrouter=198.51.100.1\ndns=198.51.100.1 114.114.114.114\n")
	if !ok || lease.IP != "198.51.100.4" || lease.Prefix != 28 || lease.Router != "198.51.100.1" || lease.DNS != "198.51.100.1" {
		t.Fatalf("lease parse wrong: %+v ok=%v", lease, ok)
	}

	if got := parseActiveUplinkFromRoute("1.1.1.1 via 198.51.100.1 dev wlan0 table 20132 src 198.51.100.4 uid 0"); got != UplinkWifiSTA {
		t.Fatalf("expected wifi_sta, got %q", got)
	}
	if got := parseActiveUplinkFromRoute("1.1.1.1 dev sipa_eth0 table sipa_eth0 src 192.0.2.1 uid 0"); got != UplinkCellular {
		t.Fatalf("expected cellular, got %q", got)
	}
	if got := parseActiveUplinkFromRoute(""); got != "none" {
		t.Fatalf("expected none, got %q", got)
	}

	if !isBr0SubnetConflict("192.168.0.1") || !isBr0SubnetConflict("192.168.0.200") {
		t.Fatal("192.168.0.0/24 must be flagged as br0 conflict")
	}
	if isBr0SubnetConflict("192.168.1.1") || isBr0SubnetConflict("198.51.100.4") || isBr0SubnetConflict("192.0.2.2") {
		t.Fatal("non-colliding subnets must not be flagged")
	}
	// Supernet overlap checks (/23, /16, /8 covering 192.168.0.0/24)
	if !isBr0PrefixConflict("192.168.1.50", 23) || !isBr0PrefixConflict("192.168.55.10", 16) || !isBr0PrefixConflict("192.0.0.1", 8) {
		t.Fatal("supernets overlapping 192.168.0.0/24 must be flagged as conflict")
	}
	if isBr0PrefixConflict("192.168.1.50", 24) || isBr0PrefixConflict("192.168.2.50", 23) || isBr0PrefixConflict("203.0.113.2", 8) {
		t.Fatal("disjoint prefixes must not be flagged as conflict")
	}
	if ssidToHex("校园网 5G") != "e6a0a1e59bade7bd91203547" {
		t.Fatalf("ssidToHex UTF-8 mismatch: %s", ssidToHex("校园网 5G"))
	}
	if quoteWpaString(`ab"c\d`) != `"ab\"c\\d"` {
		t.Fatalf("quoteWpaString mismatch: %s", quoteWpaString(`ab"c\d`))
	}

	// Network ID + SSID matching
	st2, ssid2, ip2, nid2, hasID2 := parseWpaStatusFull("id=3\nssid=Hotel\\x205G\nwpa_state=COMPLETED\nip_address=192.0.2.3\n")
	if st2 != "COMPLETED" || ssid2 != "Hotel 5G" || ip2 != "192.0.2.3" || !hasID2 || nid2 != 3 {
		t.Fatalf("parseWpaStatusFull wrong: %q %q %q id=%d has=%v", st2, ssid2, ip2, nid2, hasID2)
	}
	if !matchesTargetWifiNetwork("Hotel 5G", 3, true, "Hotel 5G", 3) {
		t.Fatal("exact network id + ssid should match")
	}
	if matchesTargetWifiNetwork("OldNet", 0, true, "Hotel 5G", 3) {
		t.Fatal("previous network id 0 must NOT match newly requested network id 3")
	}
	if matchesTargetWifiNetwork("WrongNet", 3, true, "Hotel 5G", 3) {
		t.Fatal("mismatched SSID must NOT match")
	}
	if !matchesTargetWifiNetwork("Hotel 5G", -1, false, "Hotel 5G", 3) {
		t.Fatal("exact SSID match when id omitted should match")
	}

	// PID cmdline ownership check for udhcpc
	if !isUdhcpcProcess([]byte("/data/adb/magisk/busybox\x00udhcpc\x00-i\x00wlan0\x00-r\x00198.51.100.4\x00")) {
		t.Fatal("real udhcpc cmdline rejected")
	}
	if isUdhcpcProcess([]byte("/system/bin/sh\x00/data/adb/u30pro-vpn/vpn-service.sh\x00")) || isUdhcpcProcess([]byte("udhcpc\x00-i\x00eth0\x00")) || isUdhcpcProcess(nil) {
		t.Fatal("non-wlan0-udhcpc cmdline must be rejected")
	}
}

func TestPhase3EncryptedActionsValidation(t *testing.T) {
	m := testManager(t)
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	nonce := base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	now := m.Now()

	// set-uplink valid & invalid
	restore := true
	if got, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "set-uplink", Uplink: UplinkCellular, RestoreAP: &restore}), k, now); err != nil || got.Uplink != UplinkCellular || got.RestoreAP == nil || !*got.RestoreAP {
		t.Fatalf("valid set-uplink rejected: %v", err)
	}
	if _, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "set-uplink", Uplink: "ethernet"}), k, now); err == nil {
		t.Fatal("invalid uplink accepted")
	}

	// wifi-scan exact 4 fields
	scanBase := fmt.Sprintf(`{"v":1,"issuedAt":%d,"nonce":"AAAAAAAAAAAAAAAAAAAAAA","action":"wifi-scan"}`, now.UnixMilli())
	if got, err := Decrypt(sealProbePlain(t, k, []byte(scanBase)), k, now); err != nil || got.Action != "wifi-scan" {
		t.Fatalf("valid wifi-scan rejected: %v", err)
	}
	if _, err := Decrypt(sealProbePlain(t, k, []byte(strings.TrimSuffix(scanBase, "}")+`,"ssid":"x"}`)), k, now); err == nil {
		t.Fatal("wifi-scan accepted extra field")
	}

	// wifi-connect validation
	if got, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Campus 5G", Security: "wpa2", Password: "password123"}), k, now); err != nil || got.SSID != "Campus 5G" {
		t.Fatalf("valid wpa2 wifi-connect rejected: %v", err)
	}
	if _, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "OpenHotspot", Security: "open"}), k, now); err != nil {
		t.Fatalf("valid open wifi-connect rejected: %v", err)
	}
	for _, method := range []string{"peap", "ttls"} {
		r := Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Campus-Example", Security: "eap", Identity: "example", Password: "example", EapMethod: method}
		if _, err := Decrypt(seal(t, k, r), k, now); ErrorCode(err) != "wifi_eap_unsupported" {
			t.Fatal("enterprise Wi-Fi request unexpectedly accepted")
		}
		if _, err := connectWifiSTA(context.Background(), r.SSID, r.Security, r.Identity, r.Password, r.EapMethod); ErrorCode(err) != "wifi_eap_unsupported" {
			t.Fatal("enterprise Wi-Fi request reached network operations")
		}
	}
	for _, bad := range []Request{
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "", Security: "open"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Test", Security: "open", Password: "secret123"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Test", Security: "wpa2", Password: "short"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Test", Security: "wpa2", Identity: "user", Password: "password123"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Campus-Example", Security: "eap", Password: "password123"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Campus-Example", Security: "eap", Identity: "user"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Campus-Example", Security: "eap", Identity: "user", Password: "pw", EapMethod: "tls"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Test\nBad", Security: "open"},
		{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-connect", SSID: "Test", Security: "wep", Password: "password123"},
	} {
		if _, err := Decrypt(seal(t, k, bad), k, now); err == nil {
			t.Fatalf("invalid wifi-connect accepted: %+v", bad)
		}
	}

	// wifi-forget validation
	nid := 2
	if got, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-forget", NetworkID: &nid}), k, now); err != nil || got.NetworkID == nil || *got.NetworkID != 2 {
		t.Fatalf("valid wifi-forget rejected: %v", err)
	}
	neg := -1
	if _, err := Decrypt(seal(t, k, Request{V: 1, IssuedAt: now.UnixMilli(), Nonce: nonce, Action: "wifi-forget", NetworkID: &neg}), k, now); err == nil {
		t.Fatal("negative networkId accepted")
	}
}

func TestPhase3UplinkOperationsAndScanCache(t *testing.T) {
	m, core, _, _ := setupUpdate(t)
	m.createKey()
	staOn := true
	m.DeviceProbe = func(context.Context) *DeviceHealth {
		return &DeviceHealth{UplinkActive: UplinkWifiSTA, WifiStaEnabled: &staOn}
	}
	m.UplinkSwitch = func(_ context.Context, target string, restoreAp bool) (string, error) {
		if target != UplinkWifiSTA || restoreAp {
			t.Fatalf("unexpected uplink switch args: %q %v", target, restoreAp)
		}
		return "已进入外接 Wi-Fi 模式", nil
	}
	m.WifiScan = func(context.Context) ([]WifiScanItem, error) {
		return []WifiScanItem{{SSID: "Lab-5G", RSSI: -50, Freq: 5180, Security: "wpa2"}}, nil
	}
	m.WifiConnect = func(_ context.Context, ssid, sec, identity, pw, eapMethod string) (string, error) {
		if ssid != "Lab-5G" || sec != "wpa2" || identity != "" || pw != "12345678" || eapMethod != "" {
			t.Fatalf("unexpected connect args: %q %q %q %q", ssid, sec, identity, eapMethod)
		}
		return "已连接外接 Wi-Fi「Lab-5G」", nil
	}
	forgotID := -1
	m.WifiForget = func(_ context.Context, id int) error {
		forgotID = id
		return nil
	}

	s0, _ := m.readState()
	s0.HealthCheckedAt = "2026-12-13T00:00:00Z"
	_ = m.writeState(s0)
	msg, err := m.performWithMessage(context.Background(), Request{Action: "set-uplink", Uplink: UplinkWifiSTA})
	if err != nil || !strings.Contains(msg, "外接 Wi-Fi") || core.resets != 1 {
		t.Fatalf("set-uplink failed: msg=%q err=%v resets=%d", msg, err, core.resets)
	}
	if sAfter, _ := m.readState(); sAfter.HealthCheckedAt != "" {
		t.Fatalf("set-uplink left stale HealthCheckedAt: %q", sAfter.HealthCheckedAt)
	}

	msg, err = m.performWithMessage(context.Background(), Request{Action: "wifi-scan"})
	if err != nil || !strings.Contains(msg, "1 个") {
		t.Fatalf("wifi-scan failed: msg=%q err=%v", msg, err)
	}
	st, err := m.Status()
	if err != nil || st.Device == nil || len(st.Device.WifiScan) != 1 || st.Device.WifiScan[0].SSID != "Lab-5G" {
		t.Fatalf("scan results not surfaced in Status: %+v err=%v", st.Device, err)
	}

	// Advance clock past TTL -> scan cache expires
	origNow := m.Now
	m.Now = func() time.Time { return origNow().Add(wifiScanCacheTTL + time.Minute) }
	st, _ = m.Status()
	if st.Device != nil && len(st.Device.WifiScan) != 0 {
		t.Fatalf("expired scan cache still returned: %+v", st.Device.WifiScan)
	}
	m.Now = origNow

	msg, err = m.performWithMessage(context.Background(), Request{Action: "wifi-connect", SSID: "Lab-5G", Security: "wpa2", Password: "12345678"})
	if err != nil || !strings.Contains(msg, "Lab-5G") || core.resets != 2 {
		t.Fatalf("wifi-connect failed: msg=%q err=%v resets=%d", msg, err, core.resets)
	}

	nid := 5
	if _, err = m.performWithMessage(context.Background(), Request{Action: "wifi-forget", NetworkID: &nid}); err != nil || forgotID != 5 {
		t.Fatalf("wifi-forget failed: id=%d err=%v", forgotID, err)
	}
}

func TestUdhcpcHookScripts(t *testing.T) {
	probe := buildUdhcpcHookScript("/data/adb/u30pro-vpn/sta/lease.env", false)
	if !strings.Contains(probe, "bound|renew)") || strings.Contains(probe, "ip -4 addr add") {
		t.Fatalf("probe hook should only record lease.env without mutating interfaces:\n%s", probe)
	}
	renew := buildUdhcpcHookScript("/data/adb/u30pro-vpn/sta/lease.env", true)
	for _, want := range []string{
		"is_br0_conflict",
		"is_br0_prefix_conflict",
		"clear_wlan0_routes",
		"192.168.0.*",
		"ip -4 addr add \"${ip}/${pfx}\" dev wlan0",
		"table 20132",
		"unreachable default table 20132 metric 32760",
		"U30STA_DNAT",
		"nak|leasefail)",
	} {
		if !strings.Contains(renew, want) {
			t.Fatalf("live renew hook missing %q:\n%s", want, renew)
		}
	}
	if strings.Contains(renew, "route flush table 20132") {
		t.Fatalf("live renew hook must never wholesale-flush table 20132 (causes SIM fallback window):\n%s", renew)
	}
	if strings.Contains(renew, "deconfig)") {
		t.Fatalf("live renew hook must not flush routes on startup deconfig:\n%s", renew)
	}
}

func TestStaFirewallDualStackFailClosedAndZeroWindow(t *testing.T) {
	origExec := staIptablesOutput
	origBridge := staWlanInBridge
	t.Cleanup(func() {
		staIptablesOutput = origExec
		staWlanInBridge = origBridge
	})

	type fakeTable struct {
		chains map[string][]string
	}
	state := map[string]*fakeTable{
		"/system/bin/iptables":  {chains: map[string][]string{"INPUT": {}}},
		"/system/bin/ip6tables": {chains: map[string][]string{"INPUT": {}}},
	}
	failV6 := false
	flushCount := 0
	flushHadGuard := true

	staWlanInBridge = func() bool { return false }
	staIptablesOutput = func(_ context.Context, tool string, args ...string) ([]byte, error) {
		if failV6 && strings.HasSuffix(tool, "ip6tables") {
			return nil, fmt.Errorf("ip6tables injected failure")
		}
		tbl := state[tool]
		if tbl == nil {
			return nil, fmt.Errorf("unknown tool %s", tool)
		}
		// args: -t filter <op> <chain> ...
		if len(args) < 4 || args[0] != "-t" {
			return nil, fmt.Errorf("bad args %v", args)
		}
		op, chain := args[2], args[3]
		rest := strings.Join(args[4:], " ")
		switch op {
		case "-N":
			if _, ok := tbl.chains[chain]; ok {
				return nil, fmt.Errorf("exists")
			}
			tbl.chains[chain] = []string{}
			return nil, nil
		case "-F":
			flushCount++
			hasGuard := false
			for _, r := range tbl.chains["INPUT"] {
				if r == "-i wlan0 -j DROP" {
					hasGuard = true
				}
			}
			if !hasGuard {
				flushHadGuard = false
			}
			if _, ok := tbl.chains[chain]; !ok {
				return nil, fmt.Errorf("no chain")
			}
			tbl.chains[chain] = []string{}
			return nil, nil
		case "-A":
			if _, ok := tbl.chains[chain]; !ok {
				return nil, fmt.Errorf("no chain")
			}
			tbl.chains[chain] = append(tbl.chains[chain], rest)
			return nil, nil
		case "-I":
			// -I INPUT 1 <rule...>
			if _, ok := tbl.chains[chain]; !ok {
				return nil, fmt.Errorf("no chain")
			}
			ruleStr := strings.Join(args[5:], " ")
			tbl.chains[chain] = append([]string{ruleStr}, tbl.chains[chain]...)
			return nil, nil
		case "-C":
			rules, ok := tbl.chains[chain]
			if !ok {
				return nil, fmt.Errorf("no chain")
			}
			for _, r := range rules {
				if r == rest {
					return nil, nil
				}
			}
			return nil, fmt.Errorf("not found")
		case "-D":
			rules, ok := tbl.chains[chain]
			if !ok {
				return nil, fmt.Errorf("no chain")
			}
			for i, r := range rules {
				if r == rest {
					tbl.chains[chain] = append(rules[:i], rules[i+1:]...)
					return nil, nil
				}
			}
			return nil, fmt.Errorf("not found")
		case "-S":
			rules, ok := tbl.chains[chain]
			if !ok {
				return nil, fmt.Errorf("no chain")
			}
			var sb strings.Builder
			sb.WriteString("-N " + chain + "\n")
			for _, r := range rules {
				sb.WriteString("-A " + chain + " " + r + "\n")
			}
			return []byte(sb.String()), nil
		case "-X":
			delete(tbl.chains, chain)
			return nil, nil
		}
		return nil, fmt.Errorf("unsupported op %s", op)
	}

	ctx := context.Background()
	if err := armStaFirewall(ctx); err != nil {
		t.Fatalf("armStaFirewall failed: %v", err)
	}
	if !flushHadGuard {
		t.Fatal("flush occurred without temporary INPUT wlan0 DROP guard active")
	}
	if !isStaFirewallArmed(ctx) {
		t.Fatal("expected firewall armed after dual-stack setup")
	}
	// Temp guard must be cleaned up from INPUT after rebuild
	for _, r := range state["/system/bin/iptables"].chains["INPUT"] {
		if r == "-i wlan0 -j DROP" {
			t.Fatal("stale temporary DROP guard left in IPv4 INPUT")
		}
	}

	// Second armStaFirewall call while already intact must be a zero-flush no-op
	beforeFlushes := flushCount
	if err := armStaFirewall(ctx); err != nil {
		t.Fatalf("idempotent armStaFirewall failed: %v", err)
	}
	if flushCount != beforeFlushes {
		t.Fatalf("expected zero flushes on already-valid firewall, got %d new flushes", flushCount-beforeFlushes)
	}

	// If wlan0 is still in br0, firewall MUST NOT report armed
	staWlanInBridge = func() bool { return true }
	if isStaFirewallArmed(ctx) {
		t.Fatal("must not report isolated while wlan0 is still in br0")
	}
	staWlanInBridge = func() bool { return false }

	// Tampering a middle rule (while keeping 4 rules and terminal DROP) -> must NOT report armed
	origRule1 := state["/system/bin/iptables"].chains[staFirewallChain4][1]
	state["/system/bin/iptables"].chains[staFirewallChain4][1] = "-i wlan0 -p tcp --dport 22 -j ACCEPT"
	if isStaFirewallArmed(ctx) {
		t.Fatal("must not report isolated when a middle rule was tampered")
	}
	state["/system/bin/iptables"].chains[staFirewallChain4][1] = origRule1

	// Tampering v4 chain (dropping terminal DROP) -> must NOT report armed
	state["/system/bin/iptables"].chains[staFirewallChain4] = state["/system/bin/iptables"].chains[staFirewallChain4][:3]
	if isStaFirewallArmed(ctx) {
		t.Fatal("must not report isolated when terminal DROP rule is missing")
	}

	// Mid-rebuild failure MUST keep the temporary INPUT wlan0 DROP guard active (fail-closed)
	origExecFn := staIptablesOutput
	staIptablesOutput = func(c context.Context, tool string, args ...string) ([]byte, error) {
		if strings.HasSuffix(tool, "iptables") && len(args) >= 4 && args[2] == "-A" && strings.Contains(strings.Join(args[4:], " "), "--sport 67") {
			return nil, fmt.Errorf("injected mid-rebuild rule failure")
		}
		return origExecFn(c, tool, args...)
	}
	if err := armStaFirewall(ctx); err == nil {
		t.Fatal("expected error on mid-rebuild rule failure")
	}
	staIptablesOutput = origExecFn
	guardStillPresent := false
	for _, r := range state["/system/bin/iptables"].chains["INPUT"] {
		if r == "-i wlan0 -j DROP" {
			guardStillPresent = true
		}
	}
	if !guardStillPresent {
		t.Fatal("temporary INPUT wlan0 DROP guard was removed despite failed firewall rebuild")
	}
	if isStaFirewallArmed(ctx) {
		t.Fatal("must not report armed when rebuild failed")
	}

	// disarmStaFirewall cleans up both chains and any lingering temporary guard
	disarmStaFirewall(ctx)
	for _, r := range state["/system/bin/iptables"].chains["INPUT"] {
		if r == "-i wlan0 -j DROP" {
			t.Fatal("disarmStaFirewall failed to clear lingering temp guard")
		}
	}

	// Inject IPv6 failure -> armStaFirewall must fail and isStaFirewallArmed must be false
	failV6 = true
	if err := armStaFirewall(ctx); err == nil {
		t.Fatal("armStaFirewall must fail when ip6tables fails")
	}
	if isStaFirewallArmed(ctx) {
		t.Fatal("must not report isolated when IPv6 shield failed")
	}
}

func TestSwitchUplinkCellularPureUsbRequiresUsbAndPropagatesDisableError(t *testing.T) {
	priorOwner := staOwned
	t.Cleanup(func() { staOwned = priorOwner })
	staOwned = func() bool { return true }
	origNetUp := wifiApNetUp
	origDisable := staDisableFn
	t.Cleanup(func() {
		wifiApNetUp = origNetUp
		staDisableFn = origDisable
	})

	// Switching to cellular without restoring AP (pure USB mode) must reject when usb0 is offline
	wifiApNetUp = func(iface string) (bool, bool) { return false, true }
	disableCalled := false
	staDisableFn = func(context.Context) error {
		disableCalled = true
		return nil
	}
	if _, err := switchUplink(context.Background(), UplinkCellular, false); ErrorCode(err) != "usb_required_for_wifi_off" {
		t.Fatalf("expected usb_required_for_wifi_off when usb0 offline, got %v", err)
	}
	if disableCalled {
		t.Fatal("must not tear down STA when usb0 is offline for pure-USB switch")
	}

	// When usb0 is online but disableWifiSTA fails, switchUplink must return an error
	wifiApNetUp = func(iface string) (bool, bool) { return true, true }
	staDisableFn = func(context.Context) error { return fail("wifi_sta_failed") }
	if _, err := switchUplink(context.Background(), UplinkCellular, false); ErrorCode(err) != "wifi_sta_failed" {
		t.Fatalf("expected wifi_sta_failed when disableWifiSTA fails, got %v", err)
	}

	staOwned = func() bool { return false }
	if _, err := switchUplink(context.Background(), UplinkCellular, false); ErrorCode(err) != "wifi_sta_disabled" {
		t.Fatalf("not in STA mode: %v", err)
	}
	staOwned = func() bool { return true }
	// Succeeds when usb0 is online and disableWifiSTA succeeds
	staDisableFn = func(context.Context) error { return nil }
	msg, err := switchUplink(context.Background(), UplinkCellular, false)
	if err != nil || !strings.Contains(msg, "纯 USB") {
		t.Fatalf("expected pure USB switch success, got msg=%q err=%v", msg, err)
	}
}

func TestStaNoFallbackLifecycleAndEnterErrorTeardown(t *testing.T) {
	origPrepare := staPrepare
	t.Cleanup(func() { staPrepare = origPrepare })
	staPrepare = func(context.Context) error { return nil }
	origRun := staToolRun
	origOut := staToolOutput
	origIpt := staIptablesOutput
	origBridge := staWlanInBridge
	origNetUp := wifiApNetUp
	origDisable := staDisableFn
	origProbe := staDNSProbe
	t.Cleanup(func() {
		staToolRun = origRun
		staToolOutput = origOut
		staIptablesOutput = origIpt
		staWlanInBridge = origBridge
		wifiApNetUp = origNetUp
		staDisableFn = origDisable
		staDNSProbe = origProbe
	})
	staDNSProbe = func(context.Context, string) bool { return true }

	var cmds []string
	rulesInstalled := false
	staToolRun = func(_ context.Context, _ time.Duration, tool string, args ...string) error {
		line := tool + " " + strings.Join(args, " ")
		cmds = append(cmds, line)
		if strings.Contains(line, "rule add pref 9501") {
			rulesInstalled = true
		}
		if strings.Contains(line, "rule del pref 9501") {
			rulesInstalled = false
		}
		return nil
	}
	staToolOutput = func(_ context.Context, _ time.Duration, tool string, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		if joined == "-4 rule show" {
			if rulesInstalled {
				return []byte("0:\tfrom all lookup local\n9500:\tfrom all to 192.168.0.0/24 lookup main\n9501:\tfrom all lookup 20132\n"), nil
			}
			return []byte("0:\tfrom all lookup local\n"), nil
		}
		if joined == "-4 route show table 20132 dev wlan0" {
			return []byte("198.51.100.0/28 dev wlan0 proto kernel scope link src 198.51.100.4\n"), nil
		}
		return nil, nil
	}
	staIptablesOutput = func(_ context.Context, _ string, _ ...string) ([]byte, error) { return nil, nil }

	ctx := context.Background()
	if err := ensureStaNoFallbackPolicy(ctx); err != nil {
		t.Fatalf("ensureStaNoFallbackPolicy failed: %v", err)
	}
	if !rulesInstalled {
		t.Fatal("expected pref 9501 no-fallback rule installed")
	}

	// Applying a new lease (e.g. Wi-Fi A -> Wi-Fi B) must NEVER flush table 20132 or delete pref 9501
	cmds = nil
	if err := applyStaLease(ctx, dhcpLease{IP: "198.51.100.5", Prefix: 28, Router: "198.51.100.1", DNS: "198.51.100.1"}); err != nil {
		t.Fatalf("applyStaLease failed: %v", err)
	}
	for _, c := range cmds {
		if strings.Contains(c, "rule del pref 9501") || strings.Contains(c, "route flush table 20132") {
			t.Fatalf("applyStaLease broke STA no-fallback continuity with command: %s", c)
		}
	}
	if !rulesInstalled {
		t.Fatal("pref 9501 should remain active throughout applyStaLease")
	}

	// clearStaLeaseOnly (used on forgetWifiSTA & renew startup failure) must keep pref 9501 active
	cmds = nil
	clearStaLeaseOnly(ctx)
	for _, c := range cmds {
		if strings.Contains(c, "rule del pref 9501") || strings.Contains(c, "route flush table 20132") {
			t.Fatalf("clearStaLeaseOnly must not drop pref 9501 or flush table 20132: %s", c)
		}
	}
	if !rulesInstalled {
		t.Fatal("pref 9501 must stay active after clearStaLeaseOnly")
	}

	// Only explicit teardownStaRoutes (leaving STA back to 5G) removes pref 9501
	teardownStaRoutes(ctx)
	if rulesInstalled {
		t.Fatal("teardownStaRoutes should remove pref 9501 when exiting STA")
	}

	// Upper-layer enterWifiSTAMode firewall failure MUST route through staDisableFn (never bare disarmStaFirewall)
	wifiApNetUp = func(iface string) (bool, bool) { return true, true }
	staWlanInBridge = func() bool { return false }
	staIptablesOutput = func(_ context.Context, _ string, _ ...string) ([]byte, error) {
		return nil, fmt.Errorf("firewall failure")
	}
	disableInvoked := false
	staDisableFn = func(context.Context) error {
		disableInvoked = true
		return nil
	}
	if _, err := enterWifiSTAMode(ctx); ErrorCode(err) != "wifi_sta_failed" {
		t.Fatalf("expected wifi_sta_failed, got %v", err)
	}
	if !disableInvoked {
		t.Fatal("enterWifiSTAMode failed to route firewall error through safe staDisableFn teardown")
	}
}

func TestStaDhcpDnsOutMappingAndResponsiveFallback(t *testing.T) {
	origRun := staToolRun
	origOut := staToolOutput
	origIpt := staIptablesOutput
	origProbe := staDNSProbe
	t.Cleanup(func() {
		staToolRun = origRun
		staToolOutput = origOut
		staIptablesOutput = origIpt
		staDNSProbe = origProbe
	})

	lease, ok := parseLeaseEnv("ip=192.0.2.4\nsubnet=255.255.255.0\nrouter=192.0.2.5\ndns=192.168.0.1 192.0.2.6 192.0.2.6 192.0.2.7 8.8.8.8\n")
	if !ok || lease.DNS != "192.0.2.6" || len(lease.DNSServers) != 2 || lease.DNSServers[0] != "192.0.2.6" || lease.DNSServers[1] != "192.0.2.7" {
		t.Fatalf("parseLeaseEnv multi-DNS wrong: %+v ok=%v", lease, ok)
	}

	staToolRun = func(context.Context, time.Duration, string, ...string) error { return nil }
	staToolOutput = func(context.Context, time.Duration, string, ...string) ([]byte, error) { return nil, nil }
	staDNSProbe = func(_ context.Context, srv string) bool {
		return srv == "192.0.2.7"
	}

	var iptCmds []string
	staIptablesOutput = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		line := strings.Join(args, " ")
		iptCmds = append(iptCmds, line)
		if strings.Contains(line, " -C ") {
			return nil, fmt.Errorf("not present")
		}
		return nil, nil
	}

	if err := applyStaLease(context.Background(), lease); err != nil {
		t.Fatalf("applyStaLease failed: %v", err)
	}
	joined := strings.Join(iptCmds, "\n")
	// Only verified-live DHCP DNS (second resolver) is mapped to slot 1; blocked public resolvers (223.5.5.5, 119.29.29.29) are locally rejected on -o wlan0.
	for _, want := range []string{
		"-t nat -A U30STA_DNS_OUT -p udp -d 198.19.254.1 --dport 53 -j DNAT --to-destination 192.0.2.7:53",
		"-t nat -A U30STA_DNS_OUT -p tcp -d 198.19.254.1 --dport 53 -j DNAT --to-destination 192.0.2.7:53",
		"-t nat -I OUTPUT 1 -j U30STA_DNS_OUT",
		"-t filter -A U30STA_DNS_BLK -o wlan0 -p udp -d 223.5.5.5 --dport 53 -j REJECT --reject-with icmp-port-unreachable",
		"-t filter -A U30STA_DNS_BLK -o wlan0 -p tcp -d 223.5.5.5 --dport 53 -j REJECT --reject-with tcp-reset",
		"-t filter -A U30STA_DNS_BLK -o wlan0 -p udp -d 119.29.29.29 --dport 53 -j REJECT --reject-with icmp-port-unreachable",
		"-t filter -A U30STA_DNS_BLK -o wlan0 -p tcp -d 119.29.29.29 --dport 53 -j REJECT --reject-with tcp-reset",
		"-t filter -I OUTPUT 1 -j U30STA_DNS_BLK",
		"-t nat -A U30STA_DNAT -i br0 -p udp --dport 53 -j DNAT --to-destination 192.0.2.7:53",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing expected iptables command %q in:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "--to-destination 192.0.2.6:53") {
		t.Fatalf("dead primary DHCP DNS should not be mapped when secondary is verified alive:\n%s", joined)
	}

	// Fail-open case (e.g. captive portal before login where all probes time out):
	// map all DHCP DNS and do NOT block public resolvers.
	iptCmds = nil
	staDNSProbe = func(context.Context, string) bool { return false }
	if err := applyStaLease(context.Background(), lease); err != nil {
		t.Fatalf("applyStaLease fail-open failed: %v", err)
	}
	joined = strings.Join(iptCmds, "\n")
	for _, want := range []string{
		"-t nat -A U30STA_DNS_OUT -p udp -d 198.19.254.1 --dport 53 -j DNAT --to-destination 192.0.2.6:53",
		"-t nat -A U30STA_DNS_OUT -p udp -d 198.19.254.2 --dport 53 -j DNAT --to-destination 192.0.2.7:53",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("fail-open missing %q in:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "-A U30STA_DNS_BLK") {
		t.Fatalf("fail-open must NOT install U30STA_DNS_BLK when no DHCP DNS answered:\n%s", joined)
	}

	iptCmds = nil
	clearStaLeaseOnly(context.Background())
	joined = strings.Join(iptCmds, "\n")
	if !strings.Contains(joined, "-t nat -X U30STA_DNS_OUT") || !strings.Contains(joined, "-t filter -X U30STA_DNS_BLK") {
		t.Fatalf("clearStaLeaseOnly must tear down U30STA_DNS_OUT and U30STA_DNS_BLK, got:\n%s", joined)
	}

	hook := buildUdhcpcHookScript("/data/adb/u30pro-vpn/sta/lease.env", true)
	for _, want := range []string{"U30STA_DNS_OUT", "U30STA_DNS_BLK", "198.19.254.1", "198.19.254.2", "keep_out=1", "keep_cur=1", "previous_dns", "same_dns", "-t filter -F U30STA_DNS_BLK"} {
		if !strings.Contains(hook, want) {
			t.Fatalf("renew hook missing %q", want)
		}
	}
}
