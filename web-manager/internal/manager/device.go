package manager

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	zteWebBaseURL       = "http://192.168.0.1:8080"
	wifiApSettleTimeout = 12 * time.Second
	wifiApSettlePoll    = 250 * time.Millisecond
	wifiApNetUp         = isNetUp
	usbNetIfacesFn      = listUsbNetIfaces
	wifiApInBridge      = isWlanInBridge
	wifiApSwitchFn      = zteSwitchWiFiModule
	wifiApAuth          = func() (string, error) { return (&Manager{Base: BasePath}).deviceAuth() }
)

func readTrimmedFile(path string) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(b)), true
}

func readIntFile(path string) (int, bool) {
	s, ok := readTrimmedFile(path)
	if !ok || s == "" {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return v, true
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// readSocTempC locates the true live SoC thermal sensor (soc-thmzone, typically
// thermal_zone15 on MU5358) and explicitly avoids static/uncalibrated zones
// such as wcn/usb (thermal_zone17/18).
func readSocTempC() (float64, bool) {
	if typ, ok := readTrimmedFile("/sys/class/thermal/thermal_zone15/type"); ok && typ == "soc-thmzone" {
		if raw, ok := readIntFile("/sys/class/thermal/thermal_zone15/temp"); ok && raw > 0 {
			return round1(float64(raw) / 1000.0), true
		}
	}
	entries, err := os.ReadDir("/sys/class/thermal")
	if err != nil {
		return 0, false
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "thermal_zone") {
			continue
		}
		dir := filepath.Join("/sys/class/thermal", entry.Name())
		typ, ok := readTrimmedFile(filepath.Join(dir, "type"))
		if !ok || typ != "soc-thmzone" {
			continue
		}
		if raw, ok := readIntFile(filepath.Join(dir, "temp")); ok && raw > 0 {
			return round1(float64(raw) / 1000.0), true
		}
	}
	return 0, false
}

func isNetUp(iface string) (bool, bool) {
	if carrier, ok := readTrimmedFile(filepath.Join("/sys/class/net", iface, "carrier")); ok {
		return carrier == "1", true
	}
	if oper, ok := readTrimmedFile(filepath.Join("/sys/class/net", iface, "operstate")); ok {
		return strings.EqualFold(oper, "up"), true
	}
	return false, false
}

func isUsbTetherIfaceName(name string) bool {
	return strings.HasPrefix(name, "usb") || strings.HasPrefix(name, "rndis") || strings.HasPrefix(name, "ncm")
}

func listUsbNetIfaces() []string {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return []string{"usb0"}
	}
	var out []string
	for _, e := range entries {
		if isUsbTetherIfaceName(e.Name()) {
			out = append(out, e.Name())
		}
	}
	if len(out) == 0 {
		return []string{"usb0"}
	}
	return out
}

// isUsbTetherUp reports true when any USB gadget network interface (usb0, usb1,
// rndis*, ncm*) has an active link, handling kernel interface re-numbering after
// USB gadget mode switches or replugs.
func isUsbTetherUp() (bool, bool) {
	known := false
	for _, iface := range usbNetIfacesFn() {
		up, ok := wifiApNetUp(iface)
		if ok {
			known = true
			if up {
				return true, true
			}
		}
	}
	return false, known
}

// readDeviceHealth performs fast, strictly read-only telemetry collection.
// It never writes to charging or thermal sysfs attributes.
func readDeviceHealth(ctx context.Context) *DeviceHealth {
	h := &DeviceHealth{}
	hasData := false

	if capVal, ok := readIntFile("/sys/class/power_supply/battery/capacity"); ok && capVal >= 0 && capVal <= 100 {
		h.BatteryPct = &capVal
		hasData = true
	}
	if st, ok := readTrimmedFile("/sys/class/power_supply/battery/status"); ok && st != "" {
		h.BatteryStatus = st
		hasData = true
	}
	if rawTemp, ok := readIntFile("/sys/class/power_supply/battery/temp"); ok && rawTemp > -500 && rawTemp < 1500 {
		c := round1(float64(rawTemp) / 10.0)
		h.BatteryTempC = &c
		hasData = true
	}
	if rawCur, ok := readIntFile("/sys/class/power_supply/battery/current_now"); ok {
		// Linux power_supply current_now ABI is microamps (uA).
		ma := int(math.Round(float64(rawCur) / 1000.0))
		h.BatteryCurrentMa = &ma
		hasData = true
	}
	if socC, ok := readSocTempC(); ok {
		h.SocTempC = &socC
		hasData = true
	}
	if up, ok := isUsbTetherUp(); ok {
		h.UsbOnline = &up
		hasData = true
	}
	apInBridge := isWlanInBridge()
	wlanUp, wlanKnown := isNetUp("wlan0")
	apOn := apInBridge && wlanUp
	if apInBridge || wlanKnown {
		h.WifiAPEnabled = &apOn
		hasData = true
	}
	if uplink := detectActiveUplink(ctx); uplink != "" {
		h.UplinkActive = uplink
		hasData = true
	}
	if apOn {
		f := false
		h.WifiStaEnabled = &f
		h.WifiStaConnected = &f
		h.WifiStaFirewall = &f
	} else {
		staEn := isWpaStaReady()
		h.WifiStaEnabled = &staEn
		if staEn {
			staConn := false
			if st, err := wpaCtrlRequest(wpaIfaceSock, "STATUS", 1200*time.Millisecond); err == nil {
				state, ssid, _ := parseWpaStatus(st)
				ip := wlan0IPv4()
				staConn = state == "COMPLETED" && ip != ""
				h.WifiStaSSID = ssid
				h.WifiStaIP = ip
			}
			h.WifiStaConnected = &staConn
			if staConn {
				if sig, err := wpaCtrlRequest(wpaIfaceSock, "SIGNAL_POLL", 1000*time.Millisecond); err == nil {
					h.WifiStaRSSI = parseWpaSignalPoll(sig)
				}
			}
			fw := isStaFirewallArmed(ctx)
			h.WifiStaFirewall = &fw
			if listed, err := wpaCtrlRequest(wpaIfaceSock, "LIST_NETWORKS", 1200*time.Millisecond); err == nil {
				h.WifiSaved = parseWpaSavedNetworks(listed)
			}
		} else {
			f := false
			h.WifiStaConnected = &f
			h.WifiStaFirewall = &f
		}
		hasData = true
	}

	propCtx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	if out, err := exec.CommandContext(propCtx, "/system/bin/getprop", "sys.directpower.chargingpolicy.protect").Output(); err == nil {
		v := strings.TrimSpace(string(out))
		if v == "0" || v == "1" {
			p := v == "1"
			h.DirectPowerProtect = &p
			hasData = true
		}
	}

	if !hasData {
		return nil
	}
	return h
}

func zteUpperSHA256(input string) string {
	sum := sha256.Sum256([]byte(input))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// The first-stage digest is enough for the stock login challenge. Treat it
// as a password-equivalent secret even though the original text isn't saved.
func (m *Manager) saveDevicePassword(password string) error {
	path := m.webPath("zte-web-auth")
	if password == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fail("storage_failed")
		}
		return syncDir(filepath.Dir(path))
	}
	return atomicWrite(path, []byte(zteUpperSHA256(password)), 0600)
}

func (m *Manager) deviceAuth() (string, error) {
	path := m.webPath("zte-web-auth")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return "", fail("wifi_password_required")
	}
	if err != nil || !info.Mode().IsRegular() || (!m.Test && (!ownedRoot(info) || info.Mode().Perm() != 0600)) {
		return "", fail("insecure_storage")
	}
	b, err := readBounded(path, sha256.Size*2)
	if err != nil || len(b) != sha256.Size*2 {
		return "", fail("insecure_storage")
	}
	if _, err := hex.DecodeString(string(b)); err != nil {
		return "", fail("insecure_storage")
	}
	return strings.ToUpper(string(b)), nil
}

func zteHTTPDoJSON(ctx context.Context, client *http.Client, method, rawURL, hostHeader, cookie string, form url.Values) (map[string]any, string, error) {
	var bodyReader io.Reader
	if method == http.MethodPost {
		bodyReader = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, "", err
	}
	base, _ := url.Parse(zteWebBaseURL)
	if base != nil {
		req.Header.Set("Referer", strings.TrimRight(zteWebBaseURL, "/")+"/index.html")
	}
	if hostHeader != "" {
		req.Host = hostHeader
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", errors.New("zte http status")
	}
	setCookie := ""
	for _, sc := range resp.Header.Values("Set-Cookie") {
		if first := strings.TrimSpace(strings.Split(sc, ";")[0]); first != "" {
			setCookie = first
			break
		}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
	if err != nil {
		return nil, setCookie, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, setCookie, err
	}
	return out, setCookie, nil
}

func zteFetchAD(ctx context.Context, client *http.Client, baseURL, hostHeader, cookie string) (string, error) {
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	info, _, err := zteHTTPDoJSON(ctx, client, http.MethodGet,
		baseURL+"/goform/goform_get_cmd_process?isTest=false&cmd=Language,cr_version,wa_inner_version&multi_data=1&_="+ts,
		hostHeader, "", nil)
	if err != nil {
		return "", err
	}
	wa, _ := info["wa_inner_version"].(string)
	cr, _ := info["cr_version"].(string)
	if wa == "" && cr == "" {
		return "", errors.New("missing version info")
	}
	rdResp, _, err := zteHTTPDoJSON(ctx, client, http.MethodGet,
		baseURL+"/goform/goform_get_cmd_process?isTest=false&cmd=RD&_="+strconv.FormatInt(time.Now().UnixMilli(), 10),
		hostHeader, cookie, nil)
	if err != nil {
		return "", err
	}
	rd, _ := rdResp["RD"].(string)
	if rd == "" {
		return "", errors.New("missing RD")
	}
	return zteUpperSHA256(zteUpperSHA256(wa+cr) + rd), nil
}

// zteSwitchWiFiModule talks directly to the stock ZTE local goform API in pure Go,
// eliminating root execution of unverified third-party binaries (zreq) and logging out
// cleanly afterward so the round screen is not left locked on a WebUI session.
func zteSwitchWiFiModule(ctx context.Context, enabled bool) error {
	auth, err := wifiApAuth()
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := &http.Client{
		Transport:     &http.Transport{Proxy: nil, DisableKeepAlives: true},
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	baseURL := strings.TrimRight(zteWebBaseURL, "/")
	hostHeader := ""
	if parsed, err := url.Parse(baseURL); err == nil && parsed.Hostname() == "192.168.0.1" {
		hostHeader = "192.168.0.1"
	}

	ldResp, _, err := zteHTTPDoJSON(reqCtx, client, http.MethodGet,
		baseURL+"/goform/goform_get_cmd_process?isTest=false&cmd=LD&_="+strconv.FormatInt(time.Now().UnixMilli(), 10),
		hostHeader, "", nil)
	if err != nil {
		return err
	}
	ld, _ := ldResp["LD"].(string)
	if ld == "" {
		return errors.New("missing LD")
	}

	loginForm := url.Values{}
	loginForm.Set("goformId", "LOGIN")
	loginForm.Set("isTest", "false")
	loginForm.Set("password", zteUpperSHA256(auth+ld))
	_, cookie, err := zteHTTPDoJSON(reqCtx, client, http.MethodPost,
		baseURL+"/goform/goform_set_cmd_process", hostHeader, "", loginForm)
	if err != nil || cookie == "" {
		return errors.New("zte login failed")
	}
	defer func() {
		loCtx, loCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer loCancel()
		if ad, err := zteFetchAD(loCtx, client, baseURL, hostHeader, cookie); err == nil {
			loForm := url.Values{}
			loForm.Set("isTest", "false")
			loForm.Set("goformId", "LOGOUT")
			loForm.Set("AD", ad)
			_, _, _ = zteHTTPDoJSON(loCtx, client, http.MethodPost,
				baseURL+"/goform/goform_set_cmd_process", hostHeader, cookie, loForm)
		}
	}()

	ad, err := zteFetchAD(reqCtx, client, baseURL, hostHeader, cookie)
	if err != nil {
		return err
	}
	form := url.Values{}
	form.Set("isTest", "false")
	form.Set("goformId", "switchWiFiModule")
	form.Set("AD", ad)
	if enabled {
		form.Set("SwitchOption", "1")
		form.Set("wifi_lbd_enable", "0")
	} else {
		form.Set("SwitchOption", "0")
	}
	res, _, err := zteHTTPDoJSON(reqCtx, client, http.MethodPost,
		baseURL+"/goform/goform_set_cmd_process", hostHeader, cookie, form)
	if err != nil {
		return err
	}
	if result, ok := res["result"].(string); ok && strings.EqualFold(result, "success") {
		return nil
	}
	return errors.New("switchWiFiModule rejected")
}

// setWifiAP switches the stock ZTE Wi-Fi AP module safely using the native ZTE goform client.
// Turning Wi-Fi AP off requires an active USB-C wired link so the user
// cannot lock themselves out over Wi-Fi.
func setWifiAP(ctx context.Context, enabled bool) error {
	if !enabled {
		usbUp, ok := isUsbTetherUp()
		if !ok || !usbUp {
			return fail("usb_required_for_wifi_off")
		}
	}
	if _, err := wifiApAuth(); err != nil {
		return err
	}
	if enabled {
		// Ensure STA mode & untrusted-Wi-Fi firewall shield are cleanly released before starting AP.
		// Note: wlan0 may remain detached from br0 until hostapd switches it back to AP type.
		if isWpaStaReady() || !wifiApInBridge() || isStaFirewallArmed(ctx) {
			if err := staDisableFn(ctx); err != nil || isStaFirewallArmed(ctx) {
				return fail("wifi_control_failed")
			}
		}
	}
	if err := wifiApSwitchFn(ctx, enabled); err != nil {
		return fail("wifi_control_failed")
	}
	// Wait for hostapd / wlan0 operstate to settle (note: ZTE keeps wlan0 enslaved to br0 even while DOWN).
	deadline := time.Now().Add(wifiApSettleTimeout)
	for {
		up, known := wifiApNetUp("wlan0")
		inBridge := wifiApInBridge()
		if known && ((enabled && up && inBridge) || (!enabled && !up)) {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fail("wifi_control_failed")
		}
		select {
		case <-ctx.Done():
			return fail("wifi_control_failed")
		case <-time.After(wifiApSettlePoll):
		}
	}
}
