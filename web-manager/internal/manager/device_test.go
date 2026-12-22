package manager

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestZteSwitchWiFiModuleNativeHTTPAndLogout(t *testing.T) {
	origURL := zteWebBaseURL
	origAuth := wifiApAuth
	t.Cleanup(func() { zteWebBaseURL = origURL; wifiApAuth = origAuth })
	m := testManager(t)
	if err := m.saveDevicePassword("test-only"); err != nil {
		t.Fatal(err)
	}
	wifiApAuth = m.deviceAuth

	const (
		ldVal = "TEST_LD_1234"
		waVal = "BD_U30PRO_V1"
		crVal = "CR_V1"
		rdVal = "TEST_RD_5678"
	)
	wantLoginHash := zteUpperSHA256(zteUpperSHA256("test-only") + ldVal)
	wantAD := zteUpperSHA256(zteUpperSHA256(waVal+crVal) + rdVal)

	var gotSwitchOption atomic.Value
	var loggedOut atomic.Bool
	rejectSwitch := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/goform/goform_get_cmd_process":
			switch r.URL.Query().Get("cmd") {
			case "LD":
				_ = json.NewEncoder(w).Encode(map[string]string{"LD": ldVal})
			case "Language,cr_version,wa_inner_version":
				_ = json.NewEncoder(w).Encode(map[string]string{"wa_inner_version": waVal, "cr_version": crVal})
			case "RD":
				if r.Header.Get("Cookie") != "zsid=testcookie" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"RD": rdVal})
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		case "/goform/goform_set_cmd_process":
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			switch r.Form.Get("goformId") {
			case "LOGIN":
				if r.Form.Get("password") != wantLoginHash {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				w.Header().Add("Set-Cookie", "zsid=testcookie; Path=/")
				_ = json.NewEncoder(w).Encode(map[string]string{"result": "0"})
			case "switchWiFiModule":
				if r.Header.Get("Cookie") != "zsid=testcookie" || r.Form.Get("AD") != wantAD {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				gotSwitchOption.Store(r.Form.Get("SwitchOption"))
				if rejectSwitch {
					_ = json.NewEncoder(w).Encode(map[string]string{"result": "failure"})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"result": "success"})
			case "LOGOUT":
				if r.Header.Get("Cookie") == "zsid=testcookie" && r.Form.Get("AD") == wantAD {
					loggedOut.Store(true)
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"result": "success"})
			default:
				w.WriteHeader(http.StatusBadRequest)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	zteWebBaseURL = srv.URL

	if err := zteSwitchWiFiModule(context.Background(), false); err != nil {
		t.Fatalf("zteSwitchWiFiModule(false) failed: %v", err)
	}
	if gotSwitchOption.Load() != "0" {
		t.Fatalf("expected SwitchOption=0, got %v", gotSwitchOption.Load())
	}
	if !loggedOut.Load() {
		t.Fatal("expected clean LOGOUT after switchWiFiModule")
	}

	rejectSwitch = true
	if err := zteSwitchWiFiModule(context.Background(), true); err == nil {
		t.Fatal("expected error when ZTE returns failure")
	}
}

func TestSetWifiAPFailsOnSettleTimeoutAndCancel(t *testing.T) {
	origAuth := wifiApAuth
	t.Cleanup(func() { wifiApAuth = origAuth })
	wifiApAuth = func() (string, error) { return "test", nil }
	origTimeout := wifiApSettleTimeout
	origPoll := wifiApSettlePoll
	origNetUp := wifiApNetUp
	origInBridge := wifiApInBridge
	origSwitch := wifiApSwitchFn
	t.Cleanup(func() {
		wifiApSettleTimeout = origTimeout
		wifiApSettlePoll = origPoll
		wifiApNetUp = origNetUp
		wifiApInBridge = origInBridge
		wifiApSwitchFn = origSwitch
	})

	wifiApSettleTimeout = 40 * time.Millisecond
	wifiApSettlePoll = 10 * time.Millisecond
	wifiApSwitchFn = func(context.Context, bool) error { return nil }
	wifiApInBridge = func() bool { return true }

	// Turning AP off when wlan0 never goes down must return wifi_control_failed (not nil!)
	wifiApNetUp = func(iface string) (bool, bool) {
		return true, true
	}
	if err := setWifiAP(context.Background(), false); ErrorCode(err) != "wifi_control_failed" {
		t.Fatalf("expected wifi_control_failed on settle timeout, got %v", err)
	}

	// Context cancellation during settle must also return wifi_control_failed
	wifiApSettleTimeout = 2 * time.Second
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	if err := setWifiAP(ctx, false); ErrorCode(err) != "wifi_control_failed" {
		t.Fatalf("expected wifi_control_failed on canceled settle, got %v", err)
	}

	// Succeeds immediately once wlan0 reports down
	wifiApNetUp = func(iface string) (bool, bool) {
		if iface == "usb0" {
			return true, true
		}
		return false, true
	}
	if err := setWifiAP(context.Background(), false); err != nil {
		t.Fatalf("expected success once wlan0 is down, got %v", err)
	}

	// Turning AP back ON after STA mode: wlan0 starts detached from br0 (aicwf_sdio EOPNOTSUPP
	// on manual master br0) and only re-joins br0 after hostapd (wifiApSwitchFn(true)) starts.
	origDisable := staDisableFn
	origIpt := staIptablesOutput
	t.Cleanup(func() {
		staDisableFn = origDisable
		staIptablesOutput = origIpt
	})
	apStarted := false
	staDisableFn = func(context.Context) error { return nil }
	staIptablesOutput = func(context.Context, string, ...string) ([]byte, error) { return nil, context.Canceled }
	wifiApInBridge = func() bool { return apStarted }
	wifiApNetUp = func(iface string) (bool, bool) {
		if iface == "wlan0" {
			return apStarted, true
		}
		return true, true
	}
	wifiApSwitchFn = func(_ context.Context, enabled bool) error {
		if enabled {
			apStarted = true
		}
		return nil
	}
	if err := setWifiAP(context.Background(), true); err != nil {
		t.Fatalf("setWifiAP(true) after STA mode must succeed once hostapd re-bridges wlan0, got %v", err)
	}
}

func TestUsbTetherDetectsUsb1WhenUsb0Down(t *testing.T) {
	origIfaces := usbNetIfacesFn
	origNetUp := wifiApNetUp
	t.Cleanup(func() {
		usbNetIfacesFn = origIfaces
		wifiApNetUp = origNetUp
	})

	if isUsbTetherIfaceName("sipa_usb0") || !isUsbTetherIfaceName("usb0") || !isUsbTetherIfaceName("usb1") || !isUsbTetherIfaceName("rndis0") || !isUsbTetherIfaceName("ncm0") {
		t.Fatal("unexpected USB tether interface name classification")
	}

	usbNetIfacesFn = func() []string { return []string{"usb0", "usb1"} }
	wifiApNetUp = func(iface string) (bool, bool) {
		if iface == "usb1" {
			return true, true
		}
		return false, true
	}
	if up, ok := isUsbTetherUp(); !ok || !up {
		t.Fatalf("expected usb1 up to report USB online even when usb0 is down, got up=%v ok=%v", up, ok)
	}

	wifiApNetUp = func(iface string) (bool, bool) { return false, true }
	if up, ok := isUsbTetherUp(); !ok || up {
		t.Fatalf("expected USB offline when both usb0 and usb1 are down, got up=%v ok=%v", up, ok)
	}
}
