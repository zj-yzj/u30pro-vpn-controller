package manager

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	staFirewallChain4    = "U30STA_INPUT"
	staFirewallChain6    = "U30STA6_INPUT"
	staForwardChain4     = "U30STA_FORWARD"
	staNatChain4         = "U30STA_NAT"
	staDnsNatChain4      = "U30STA_DNAT"
	staDnsOutNatChain4   = "U30STA_DNS_OUT"
	staDnsBlockOutChain4 = "U30STA_DNS_BLK"
	staSynthDNS1         = "198.19.254.1"
	staSynthDNS2         = "198.19.254.2"
	staRouteTable        = "20132"
	staRulePrefLan       = "9500"
	staRulePrefMain      = "9501"
	wpaGlobalSock        = "/dev/socket/wpa_wlan0"
	wpaCtrlDir           = "/data/vendor/wifi/wpa/sockets"
	wpaIfaceSock         = "/data/vendor/wifi/wpa/sockets/wlan0"
	wpaConfDir           = "/data/vendor/wifi/wpa/u30-community"
	wpaConfPath          = wpaConfDir + "/wpa.conf"
	staWorkDir           = "/data/adb/u30pro-vpn/sta"
	busyboxPath          = "/data/adb/magisk/busybox"
	wifiScanCacheTTL     = 10 * time.Minute
)

var br0SubnetPrefix = netip.MustParsePrefix("192.168.0.0/24")

type wifiScanDisk struct {
	ScannedAt int64          `json:"scannedAt"`
	Items     []WifiScanItem `json:"items"`
}

type dhcpLease struct {
	IP         string
	Subnet     string
	Prefix     int
	Router     string
	DNS        string
	DNSServers []string
}

// isWlanInBridge reports whether wlan0 is currently enslaved to br0.
func isWlanInBridge() bool {
	_, err := os.Lstat("/sys/class/net/br0/brif/wlan0")
	return err == nil
}

// isWifiAPRunning returns true only when stock AP is actually up on wlan0 (inside br0 and link UP).
func isWifiAPRunning() bool {
	if !staWlanInBridge() {
		return false
	}
	up, ok := wifiApNetUp("wlan0")
	return ok && up
}

// wlan0IPv4 returns the first non-loopback/non-link-local IPv4 address on wlan0.
func wlan0IPv4() string {
	iface, err := net.InterfaceByName("wlan0")
	if err != nil {
		return ""
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP == nil {
			continue
		}
		v4 := ipNet.IP.To4()
		if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
			continue
		}
		return v4.String()
	}
	return ""
}

// isBr0SubnetConflict detects whether an upstream Wi-Fi IPv4 collides with br0 (192.168.0.0/24).
func isBr0SubnetConflict(ipStr string) bool {
	return isBr0PrefixConflict(ipStr, 32)
}

// isBr0PrefixConflict detects whether an upstream Wi-Fi IPv4 CIDR (including supernets
// such as /23, /22, /16, or /8) overlaps br0 (192.168.0.0/24).
func isBr0PrefixConflict(ipStr string, prefix int) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(ipStr))
	if err != nil || !addr.Is4() {
		return false
	}
	if prefix <= 0 || prefix > 32 {
		prefix = 24
	}
	return netip.PrefixFrom(addr, prefix).Masked().Overlaps(br0SubnetPrefix)
}

// isUdhcpcProcess verifies a /proc/<pid>/cmdline buffer belongs to our wlan0 udhcpc daemon
// before signaling it, preventing accidental kills after PID reuse across reboots.
func isUdhcpcProcess(cmdline []byte) bool {
	if len(cmdline) == 0 {
		return false
	}
	parts := strings.Split(string(cmdline), "\x00")
	hasUdhcpc := false
	hasWlan0 := false
	for _, p := range parts {
		if p == "" {
			continue
		}
		if p == "udhcpc" || strings.HasSuffix(p, "/udhcpc") {
			hasUdhcpc = true
		}
		if p == "wlan0" {
			hasWlan0 = true
		}
	}
	return hasUdhcpc && hasWlan0
}

func matchesTargetWifiNetwork(gotSSID string, gotID int, hasID bool, targetSSID string, targetID int) bool {
	wantSSID := sanitizeSSID(targetSSID)
	if hasID {
		if gotID != targetID {
			return false
		}
		if gotSSID != "" && wantSSID != "" && gotSSID != wantSSID {
			return false
		}
		return true
	}
	return gotSSID != "" && gotSSID == wantSSID
}

func ssidToHex(ssid string) string {
	return hex.EncodeToString([]byte(ssid))
}

// unescapeWpaSSID decodes wpa_supplicant's C/hex-escaped SSID representation (e.g. \xe6\xa0\xa1).
func unescapeWpaSSID(raw string) string {
	var out []byte
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' && i+1 < len(raw) {
			next := raw[i+1]
			if next == 'x' && i+3 < len(raw) {
				if v, err := strconv.ParseUint(raw[i+2:i+4], 16, 8); err == nil {
					out = append(out, byte(v))
					i += 3
					continue
				}
			}
			switch next {
			case '\\', '"':
				out = append(out, next)
				i++
				continue
			case 't':
				out = append(out, ' ')
				i++
				continue
			}
		}
		out = append(out, raw[i])
	}
	return sanitizeSSID(string(out))
}

func quoteWpaString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '\\' || ch == '"' {
			b.WriteByte('\\')
		}
		b.WriteByte(ch)
	}
	b.WriteByte('"')
	return b.String()
}

func sanitizeSSID(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 && strings.HasPrefix(raw, "\"") && strings.HasSuffix(raw, "\"") {
		raw = raw[1 : len(raw)-1]
	}
	var b strings.Builder
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
		if b.Len() >= 64 {
			break
		}
	}
	return strings.TrimSpace(b.String())
}

// parseActiveUplinkFromRoute inspects `ip -4 route get 1.1.1.1` output.
func parseActiveUplinkFromRoute(out string) string {
	fields := strings.Fields(out)
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "dev" {
			switch fields[i+1] {
			case "wlan0":
				return UplinkWifiSTA
			case "sipa_eth0":
				return UplinkCellular
			default:
				if strings.HasPrefix(fields[i+1], "sipa_eth") || strings.HasPrefix(fields[i+1], "rmnet") {
					return UplinkCellular
				}
			}
		}
	}
	return "none"
}

func detectActiveUplink(ctx context.Context) string {
	c, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(c, "/system/bin/ip", "-4", "route", "get", "1.1.1.1").Output()
	if err != nil {
		return "none"
	}
	return parseActiveUplinkFromRoute(string(out))
}

// parseWpaStatusFull parses key=value lines from `wpa_supplicant` STATUS command, including network id.
func parseWpaStatusFull(out string) (wpaState, ssid, ipAddr string, netID int, hasID bool) {
	netID = -1
	for _, rawLine := range strings.Split(out, "\n") {
		line := strings.TrimSpace(rawLine)
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch k {
		case "wpa_state":
			wpaState = strings.TrimSpace(v)
		case "ssid":
			ssid = unescapeWpaSSID(v)
		case "ip_address":
			ipAddr = strings.TrimSpace(v)
		case "id":
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n >= 0 {
				netID = n
				hasID = true
			}
		}
	}
	return wpaState, ssid, ipAddr, netID, hasID
}

// parseWpaStatus parses key=value lines from `wpa_supplicant` STATUS command.
func parseWpaStatus(out string) (wpaState, ssid, ipAddr string) {
	wpaState, ssid, ipAddr, _, _ = parseWpaStatusFull(out)
	return wpaState, ssid, ipAddr
}

// parseWpaSignalPoll parses `SIGNAL_POLL` output for RSSI.
func parseWpaSignalPoll(out string) *int {
	for _, rawLine := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(rawLine), "=")
		if ok && k == "RSSI" {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n >= -127 && n <= 0 {
				return &n
			}
		}
	}
	return nil
}

func classifyScanSecurity(flags string) string {
	upper := strings.ToUpper(flags)
	if strings.Contains(upper, "EAP") {
		return "eap"
	}
	hasWPA2 := strings.Contains(upper, "WPA2-PSK") || strings.Contains(upper, "RSN-PSK") || strings.Contains(upper, "WPA-PSK")
	hasSAE := strings.Contains(upper, "SAE") || strings.Contains(upper, "WPA3")
	switch {
	case hasSAE && !hasWPA2:
		return "wpa3"
	case hasWPA2 || hasSAE:
		return "wpa2"
	case strings.Contains(upper, "OWE"):
		return "owe"
	default:
		return "open"
	}
}

// parseWpaScanResults parses `wpa_supplicant` SCAN_RESULTS (tab-separated) output,
// deduplicating by SSID (keeping strongest signal) and sorting by RSSI descending.
func parseWpaScanResults(out string) []WifiScanItem {
	best := map[string]WifiScanItem{}
	for _, rawLine := range strings.Split(out, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if line == "" || strings.HasPrefix(line, "bssid ") {
			continue
		}
		parts := strings.SplitN(line, "\t", 5)
		if len(parts) < 5 {
			continue
		}
		freq, errF := strconv.Atoi(strings.TrimSpace(parts[1]))
		rssi, errR := strconv.Atoi(strings.TrimSpace(parts[2]))
		if errF != nil || errR != nil {
			continue
		}
		ssid := unescapeWpaSSID(parts[4])
		if ssid == "" {
			continue
		}
		item := WifiScanItem{
			SSID:     ssid,
			RSSI:     rssi,
			Freq:     freq,
			Security: classifyScanSecurity(parts[3]),
		}
		if prev, exists := best[ssid]; !exists || item.RSSI > prev.RSSI {
			best[ssid] = item
		}
	}
	items := make([]WifiScanItem, 0, len(best))
	for _, item := range best {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].RSSI != items[j].RSSI {
			return items[i].RSSI > items[j].RSSI
		}
		return items[i].SSID < items[j].SSID
	})
	if len(items) > 30 {
		items = items[:30]
	}
	return items
}

// parseWpaSavedNetworks parses `wpa_supplicant` LIST_NETWORKS (tab-separated) output.
func parseWpaSavedNetworks(out string) []WifiSavedNetwork {
	items := []WifiSavedNetwork{}
	for _, rawLine := range strings.Split(out, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if line == "" || strings.HasPrefix(line, "network id") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || id < 0 {
			continue
		}
		ssid := unescapeWpaSSID(parts[1])
		if ssid == "" {
			continue
		}
		sec := "saved"
		if len(parts) >= 4 && strings.Contains(strings.ToUpper(parts[3]), "CURRENT") {
			sec = "current"
		}
		items = append(items, WifiSavedNetwork{ID: id, SSID: ssid, Security: sec})
		if len(items) >= 32 {
			break
		}
	}
	return items
}

func maskToPrefixLen(maskStr string) int {
	ip := net.ParseIP(strings.TrimSpace(maskStr)).To4()
	if ip == nil {
		return 24
	}
	ones, bits := net.IPv4Mask(ip[0], ip[1], ip[2], ip[3]).Size()
	if bits == 0 || ones <= 0 || ones > 32 {
		return 24
	}
	return ones
}

func parseLeaseEnv(raw string) (dhcpLease, bool) {
	var l dhcpLease
	l.Prefix = 24
	for _, rawLine := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(rawLine), "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "ip":
			l.IP = v
		case "subnet":
			l.Subnet = v
			l.Prefix = maskToPrefixLen(v)
		case "router":
			fields := strings.Fields(v)
			if len(fields) > 0 {
				l.Router = fields[0]
			}
		case "dns":
			for _, tok := range strings.Fields(v) {
				addr, err := netip.ParseAddr(tok)
				if err != nil || !addr.Is4() || isBr0SubnetConflict(tok) {
					continue
				}
				dup := false
				for _, prev := range l.DNSServers {
					if prev == tok {
						dup = true
						break
					}
				}
				if !dup {
					l.DNSServers = append(l.DNSServers, tok)
					if len(l.DNSServers) == 2 {
						break
					}
				}
			}
		}
	}
	if l.IP == "" || l.Router == "" {
		return l, false
	}
	if _, err := netip.ParseAddr(l.IP); err != nil {
		return l, false
	}
	if _, err := netip.ParseAddr(l.Router); err != nil {
		return l, false
	}
	if len(l.DNSServers) == 0 && !isBr0SubnetConflict(l.Router) {
		l.DNSServers = []string{l.Router}
	}
	if len(l.DNSServers) > 0 {
		l.DNS = l.DNSServers[0]
	}
	return l, true
}

func probeUdpDNSServer(ctx context.Context, server string) bool {
	txid := make([]byte, 2)
	_, _ = rand.Read(txid)
	// Minimal RFC 1035 query for root NS (. IN NS, RD=1): purely local to the DHCP resolver.
	req := []byte{
		txid[0], txid[1], 0x01, 0x00,
		0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x02, 0x00, 0x01,
	}
	d := net.Dialer{Timeout: 450 * time.Millisecond}
	conn, err := d.DialContext(ctx, "udp4", net.JoinHostPort(server, "53"))
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(450 * time.Millisecond))
	if _, err = conn.Write(req); err != nil {
		return false
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	return err == nil && n >= 12 && buf[0] == txid[0] && buf[1] == txid[1]
}

var staDNSProbe = probeUdpDNSServer

var staPublicDNSServers = []string{"223.5.5.5", "119.29.29.29"}

// probeDNSBatch probes a set of unique IPv4 resolvers concurrently within a single 500ms budget.
func probeDNSBatch(ctx context.Context, servers []string) map[string]bool {
	res := make(map[string]bool, len(servers))
	if staDNSProbe == nil || len(servers) == 0 {
		return res
	}
	unique := make([]string, 0, len(servers))
	for _, s := range servers {
		if s == "" {
			continue
		}
		if _, exists := res[s]; !exists {
			res[s] = false
			unique = append(unique, s)
		}
	}
	if len(unique) == 0 {
		return res
	}
	probeCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	type outcome struct {
		srv string
		ok  bool
	}
	ch := make(chan outcome, len(unique))
	for _, srv := range unique {
		srv := srv
		go func() {
			ch <- outcome{srv: srv, ok: staDNSProbe(probeCtx, srv)}
		}()
	}
	for range unique {
		select {
		case o := <-ch:
			res[o.srv] = o.ok
		case <-probeCtx.Done():
			return res
		}
	}
	return res
}

// wpaCtrlRequest sends a command over a wpa_supplicant Unix datagram control socket.
func wpaCtrlRequest(sockPath, cmd string, timeout time.Duration) (string, error) {
	if _, err := os.Stat(sockPath); err != nil {
		return "", err
	}
	rnd := make([]byte, 6)
	_, _ = rand.Read(rnd)
	cliPath := filepath.Join(wpaCtrlDir, "u30cli-"+strconv.Itoa(os.Getpid())+"-"+hex.EncodeToString(rnd)+".sock")
	_ = os.Remove(cliPath)
	localAddr := &net.UnixAddr{Name: cliPath, Net: "unixgram"}
	remoteAddr := &net.UnixAddr{Name: sockPath, Net: "unixgram"}
	conn, err := net.ListenUnixgram("unixgram", localAddr)
	if err != nil {
		return "", err
	}
	defer func() {
		conn.Close()
		_ = os.Remove(cliPath)
	}()
	// wpa_supplicant runs as uid=wifi; allow it to sendto() our reply socket.
	if err = os.Chmod(cliPath, 0666); err != nil {
		return "", err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err = conn.WriteToUnix([]byte(cmd), remoteAddr); err != nil {
		return "", err
	}
	buf := make([]byte, 65536)
	for i := 0; i < 8; i++ {
		n, _, err := conn.ReadFromUnix(buf)
		if err != nil {
			return "", err
		}
		reply := string(buf[:n])
		if strings.HasPrefix(reply, "<") {
			continue
		}
		return reply, nil
	}
	return "", fail("wifi_sta_failed")
}

func isWpaStaReady() bool {
	if isWlanInBridge() {
		return false
	}
	reply, err := wpaCtrlRequest(wpaIfaceSock, "PING", 1200*time.Millisecond)
	return err == nil && strings.TrimSpace(reply) == "PONG"
}

func ensureWpaConfFile() error {
	uid, gid := fileOwner(wpaCtrlDir, 1010, 1010)
	if err := os.Mkdir(wpaConfDir, 0770); err != nil && !os.IsExist(err) {
		return err
	}
	if info, err := os.Lstat(wpaConfDir); err != nil || !info.IsDir() {
		return fail("insecure_storage")
	}
	if err := os.Chown(wpaConfDir, uid, gid); err != nil {
		return err
	}
	if err := os.Chmod(wpaConfDir, 0770); err != nil {
		return err
	}
	if _, err := os.Lstat(wpaConfPath); os.IsNotExist(err) {
		baseConf := "ctrl_interface=/data/vendor/wifi/wpa/sockets\nupdate_config=1\np2p_disabled=1\nsae_pwe=2\npmf=1\n"
		if err = atomicWrite(wpaConfPath, []byte(baseConf), 0600); err != nil {
			return err
		}
	}
	if info, err := os.Lstat(wpaConfPath); err != nil || !info.Mode().IsRegular() {
		return fail("insecure_storage")
	}
	if err := os.Chown(wpaConfPath, uid, gid); err != nil {
		return err
	}
	return os.Chmod(wpaConfPath, 0600)
}

func runTool(ctx context.Context, timeout time.Duration, tool string, args ...string) error {
	c, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return exec.CommandContext(c, tool, args...).Run()
}

var (
	staIptablesOutput = func(ctx context.Context, tool string, args ...string) ([]byte, error) {
		c, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		full := append([]string{"-w", "2"}, args...)
		return exec.CommandContext(c, tool, full...).Output()
	}
	staWlanInBridge = isWlanInBridge
)

func runIptables(ctx context.Context, tool string, args ...string) error {
	_, err := staIptablesOutput(ctx, tool, args...)
	return err
}

func staFirewallV4Rules() [][]string {
	return [][]string{
		{"-t", "filter", "-A", staFirewallChain4, "-i", "wlan0", "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "ACCEPT"},
		{"-t", "filter", "-A", staFirewallChain4, "-i", "wlan0", "-p", "udp", "--sport", "67", "--dport", "68", "-j", "ACCEPT"},
		{"-t", "filter", "-A", staFirewallChain4, "-i", "wlan0", "-p", "icmp", "--icmp-type", "echo-reply", "-j", "ACCEPT"},
		{"-t", "filter", "-A", staFirewallChain4, "-i", "wlan0", "-j", "DROP"},
	}
}

func staFirewallV6Rules() [][]string {
	return [][]string{
		{"-t", "filter", "-A", staFirewallChain6, "-i", "wlan0", "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "ACCEPT"},
		{"-t", "filter", "-A", staFirewallChain6, "-i", "wlan0", "-p", "ipv6-icmp", "-j", "ACCEPT"},
		{"-t", "filter", "-A", staFirewallChain6, "-i", "wlan0", "-p", "udp", "--sport", "547", "--dport", "546", "-j", "ACCEPT"},
		{"-t", "filter", "-A", staFirewallChain6, "-i", "wlan0", "-j", "DROP"},
	}
}

// validateStaChainDump confirms `iptables -S <chain>` contains the exact expected
// number of rules and terminates with `-A <chain> -i wlan0 -j DROP`.
func validateStaChainDump(chain, dump string, wantCount int) bool {
	prefix := "-A " + chain + " "
	var rules []string
	for _, rawLine := range strings.Split(dump, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, prefix) {
			rules = append(rules, line)
		}
	}
	if len(rules) != wantCount {
		return false
	}
	return rules[len(rules)-1] == "-A "+chain+" -i wlan0 -j DROP"
}

func isStaFirewallChainValid(ctx context.Context, tool, chain string, rules [][]string) bool {
	if runIptables(ctx, tool, "-t", "filter", "-C", "INPUT", "-j", chain) != nil {
		return false
	}
	for _, r := range rules {
		checkArgs := make([]string, len(r))
		copy(checkArgs, r)
		for i, a := range checkArgs {
			if a == "-A" {
				checkArgs[i] = "-C"
				break
			}
		}
		if runIptables(ctx, tool, checkArgs...) != nil {
			return false
		}
	}
	out, err := staIptablesOutput(ctx, tool, "-t", "filter", "-S", chain)
	if err != nil {
		return false
	}
	return validateStaChainDump(chain, string(out), len(rules))
}

func removeStaTempGuard(ctx context.Context, tool string) {
	for i := 0; i < 4; i++ {
		if runIptables(ctx, tool, "-t", "filter", "-D", "INPUT", "-i", "wlan0", "-j", "DROP") != nil {
			break
		}
	}
}

// armStaFirewallChain ensures a single address-family inbound shield chain is active
// with zero open-window during rebuilds: if already intact it is a no-op; otherwise
// a temporary top-of-INPUT DROP guard on wlan0 covers the flush/repopulate window
// and is ONLY removed after the rebuilt chain passes full verification (fail-closed).
func armStaFirewallChain(ctx context.Context, tool, chain string, rules [][]string) error {
	if isStaFirewallChainValid(ctx, tool, chain, rules) {
		removeStaTempGuard(ctx, tool)
		return nil
	}
	_ = runIptables(ctx, tool, "-t", "filter", "-N", chain)
	tempGuard := []string{"-t", "filter", "-I", "INPUT", "1", "-i", "wlan0", "-j", "DROP"}
	if err := runIptables(ctx, tool, tempGuard...); err != nil {
		return err
	}

	if err := runIptables(ctx, tool, "-t", "filter", "-F", chain); err != nil {
		return err
	}
	for _, r := range rules {
		if err := runIptables(ctx, tool, r...); err != nil {
			return err
		}
	}
	if runIptables(ctx, tool, "-t", "filter", "-C", "INPUT", "-j", chain) != nil {
		if err := runIptables(ctx, tool, "-t", "filter", "-I", "INPUT", "1", "-j", chain); err != nil {
			return err
		}
	}
	if !isStaFirewallChainValid(ctx, tool, chain, rules) {
		return fail("wifi_sta_failed")
	}
	removeStaTempGuard(ctx, tool)
	return nil
}

// armStaFirewall creates U30STA_INPUT (v4) and U30STA6_INPUT (v6) to block all
// unsolicited inbound packets arriving on untrusted external Wi-Fi (wlan0)
// while keeping br0/usb0 (192.168.0.1) management access 100% open.
// Both IPv4 and IPv6 chains are mandatory (fail-closed on either error).
func armStaFirewall(ctx context.Context) error {
	if err := armStaFirewallChain(ctx, "/system/bin/iptables", staFirewallChain4, staFirewallV4Rules()); err != nil {
		return err
	}
	if err := armStaFirewallChain(ctx, "/system/bin/ip6tables", staFirewallChain6, staFirewallV6Rules()); err != nil {
		return err
	}
	return nil
}

func deleteChain(ctx context.Context, tool, table, parent, chain string) {
	for i := 0; i < 4; i++ {
		if runIptables(ctx, tool, "-t", table, "-D", parent, "-j", chain) != nil {
			break
		}
	}
	_ = runIptables(ctx, tool, "-t", table, "-F", chain)
	_ = runIptables(ctx, tool, "-t", table, "-X", chain)
}

func disarmStaFirewall(ctx context.Context) {
	deleteChain(ctx, "/system/bin/iptables", "filter", "INPUT", staFirewallChain4)
	deleteChain(ctx, "/system/bin/ip6tables", "filter", "INPUT", staFirewallChain6)
	removeStaTempGuard(ctx, "/system/bin/iptables")
	removeStaTempGuard(ctx, "/system/bin/ip6tables")
}

// isStaFirewallArmed returns true only when wlan0 is detached from br0 AND both
// IPv4 and IPv6 inbound DROP shields are completely verified.
func isStaFirewallArmed(ctx context.Context) bool {
	if staWlanInBridge() {
		return false
	}
	return isStaFirewallChainValid(ctx, "/system/bin/iptables", staFirewallChain4, staFirewallV4Rules()) &&
		isStaFirewallChainValid(ctx, "/system/bin/ip6tables", staFirewallChain6, staFirewallV6Rules())
}

var (
	staToolRun = func(ctx context.Context, timeout time.Duration, tool string, args ...string) error {
		return runTool(ctx, timeout, tool, args...)
	}
	staToolOutput = func(ctx context.Context, timeout time.Duration, tool string, args ...string) ([]byte, error) {
		c, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return exec.CommandContext(c, tool, args...).Output()
	}
)

func stopStaUdhcpc() {
	// Stop any verified background udhcpc daemon cleanly (validate /proc/<pid>/cmdline first).
	if b, err := os.ReadFile(filepath.Join(staWorkDir, "udhcpc.pid")); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && pid > 1 {
			if cmdline, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline")); err == nil && isUdhcpcProcess(cmdline) {
				if p, err := os.FindProcess(pid); err == nil {
					_ = p.Signal(syscall.SIGTERM)
				}
			}
		}
		_ = os.Remove(filepath.Join(staWorkDir, "udhcpc.pid"))
	}
}

// ensureStaNoFallbackPolicy pins the unreachable default backstop in table 20132
// and installs pref 9500/9501 policy rules idempotently so STA mode never falls
// back onto SIM cellular data while idle, switching Wi-Fi, or recovering leases.
func ensureStaNoFallbackPolicy(ctx context.Context) error {
	if err := staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "replace", "unreachable", "default", "table", staRouteTable, "metric", "32760"); err != nil {
		return err
	}
	rulesOut, _ := staToolOutput(ctx, 2*time.Second, "/system/bin/ip", "-4", "rule", "show")
	rulesStr := string(rulesOut)
	hasLan, hasMain := false, false
	for _, line := range strings.Split(rulesStr, "\n") {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, staRulePrefLan+":") && strings.Contains(l, "192.168.0.0/24") && strings.Contains(l, "lookup main") {
			hasLan = true
		}
		if strings.HasPrefix(l, staRulePrefMain+":") && strings.Contains(l, "lookup "+staRouteTable) {
			hasMain = true
		}
	}
	if !hasLan {
		if err := staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "rule", "add", "pref", staRulePrefLan, "to", "192.168.0.0/24", "lookup", "main"); err != nil {
			return err
		}
	}
	if !hasMain {
		if err := staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "rule", "add", "pref", staRulePrefMain, "lookup", staRouteTable); err != nil {
			return err
		}
	}
	return nil
}

// clearStaLeaseOnly stops background udhcpc and removes wlan0's lease routes/NAT
// WITHOUT removing pref 9500/9501 or the unreachable default backstop in table 20132.
func clearStaLeaseOnly(ctx context.Context) {
	stopStaUdhcpc()
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "replace", "unreachable", "default", "table", staRouteTable, "metric", "32760")
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "del", "default", "table", staRouteTable, "metric", "10")
	if out, err := staToolOutput(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "show", "table", staRouteTable, "dev", "wlan0"); err == nil {
		for _, rawLine := range strings.Split(string(out), "\n") {
			fields := strings.Fields(rawLine)
			if len(fields) == 0 {
				continue
			}
			args := append([]string{"-4", "route", "del"}, fields...)
			args = append(args, "table", staRouteTable)
			_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", args...)
		}
	}
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "addr", "flush", "dev", "wlan0")
	deleteChain(ctx, "/system/bin/iptables", "filter", "oem_fwd", staForwardChain4)
	deleteChain(ctx, "/system/bin/iptables", "nat", "POSTROUTING", staNatChain4)
	deleteChain(ctx, "/system/bin/iptables", "nat", "PREROUTING", staDnsNatChain4)
	deleteChain(ctx, "/system/bin/iptables", "nat", "OUTPUT", staDnsOutNatChain4)
	deleteChain(ctx, "/system/bin/iptables", "filter", "OUTPUT", staDnsBlockOutChain4)
}

func teardownStaRoutes(ctx context.Context) {
	clearStaLeaseOnly(ctx)
	for i := 0; i < 4; i++ {
		if staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "rule", "del", "pref", staRulePrefMain, "lookup", staRouteTable) != nil {
			break
		}
	}
	for i := 0; i < 4; i++ {
		if staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "rule", "del", "pref", staRulePrefLan, "to", "192.168.0.0/24", "lookup", "main") != nil {
			break
		}
	}
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "flush", "table", staRouteTable)
}

// applyStaLease configures wlan0 IPv4, routing table 20132, and VPN-OFF forwarding/NAT/DNS
// while keeping the STA no-fallback policy continuously active across network switches.
func applyStaLease(ctx context.Context, lease dhcpLease) error {
	if isBr0PrefixConflict(lease.IP, lease.Prefix) || isBr0SubnetConflict(lease.Router) {
		return fail("wifi_subnet_conflict")
	}
	clearStaLeaseOnly(ctx)
	if err := ensureStaNoFallbackPolicy(ctx); err != nil {
		return fail("wifi_connect_failed")
	}
	cidr := lease.IP + "/" + strconv.Itoa(lease.Prefix)
	if err := staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "addr", "add", cidr, "dev", "wlan0"); err != nil {
		clearStaLeaseOnly(ctx)
		return fail("wifi_connect_failed")
	}
	if pfx, err := netip.ParsePrefix(cidr); err == nil {
		_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "replace", pfx.Masked().String(), "dev", "wlan0", "src", lease.IP, "table", staRouteTable)
	}
	if err := staToolRun(ctx, 2*time.Second, "/system/bin/ip", "-4", "route", "replace", "default", "via", lease.Router, "dev", "wlan0", "src", lease.IP, "metric", "10", "table", staRouteTable); err != nil {
		clearStaLeaseOnly(ctx)
		return fail("wifi_connect_failed")
	}
	// VPN-OFF direct forwarding via oem_fwd (sits AFTER U30VPN4FORWARD, BEFORE tetherctrl_FORWARD).
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-N", staForwardChain4)
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-F", staForwardChain4)
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-A", staForwardChain4, "-i", "br0", "-o", "wlan0", "-j", "ACCEPT")
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-A", staForwardChain4, "-i", "wlan0", "-o", "br0", "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "ACCEPT")
	if runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-C", "oem_fwd", "-j", staForwardChain4) != nil {
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-I", "oem_fwd", "1", "-j", staForwardChain4)
	}
	// NAT MASQUERADE for br0 -> wlan0 (VPN-OFF tethering & captive portal access).
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-N", staNatChain4)
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-F", staNatChain4)
	_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-A", staNatChain4, "-o", "wlan0", "-j", "MASQUERADE")
	if runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-C", "POSTROUTING", "-j", staNatChain4) != nil {
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-I", "POSTROUTING", "1", "-j", staNatChain4)
	}
	dnsServers := make([]string, 0, 2)
	for _, s := range lease.DNSServers {
		if s != "" && !isBr0SubnetConflict(s) {
			dnsServers = append(dnsServers, s)
			if len(dnsServers) == 2 {
				break
			}
		}
	}
	if len(dnsServers) == 0 && lease.DNS != "" && !isBr0SubnetConflict(lease.DNS) {
		dnsServers = append(dnsServers, lease.DNS)
	}
	// Probe DHCP DNS + public resolvers concurrently once per Wi-Fi join (<=500ms):
	// 1) Prefer only verified-live DHCP DNS in U30STA_DNS_OUT / U30STA_DNAT so dead
	//    primaries (e.g. an unavailable primary) never receive wasted queries; fail open to
	//    all DHCP DNS if none answered (e.g. pre-login captive portal).
	// 2) If at least one DHCP DNS is verified alive AND a public resolver (223.5.5.5 /
	//    119.29.29.29) is blocked on this Wi-Fi, reject it locally on -o wlan0 so zero
	//    blocked UDP/TCP:53 packets ever hit the upstream firewall.
	var liveDhcp []string
	var blockedPub []string
	if len(dnsServers) > 0 {
		toProbe := make([]string, 0, len(dnsServers)+len(staPublicDNSServers))
		toProbe = append(toProbe, dnsServers...)
		toProbe = append(toProbe, staPublicDNSServers...)
		probeRes := probeDNSBatch(ctx, toProbe)
		for _, srv := range dnsServers {
			if probeRes[srv] {
				liveDhcp = append(liveDhcp, srv)
			}
		}
		if len(liveDhcp) > 0 {
			for _, pub := range staPublicDNSServers {
				isDhcp := false
				for _, d := range liveDhcp {
					if d == pub {
						isDhcp = true
						break
					}
				}
				if !isDhcp && !probeRes[pub] {
					blockedPub = append(blockedPub, pub)
				}
			}
		}
	}
	mappedDhcp := liveDhcp
	if len(mappedDhcp) == 0 {
		mappedDhcp = dnsServers
	}
	if len(mappedDhcp) > 0 {
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-N", staDnsOutNatChain4)
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-F", staDnsOutNatChain4)
		synthSlots := []string{staSynthDNS1, staSynthDNS2}
		for i, srv := range mappedDhcp {
			if i >= len(synthSlots) {
				break
			}
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-A", staDnsOutNatChain4, "-p", "udp", "-d", synthSlots[i], "--dport", "53", "-j", "DNAT", "--to-destination", srv+":53")
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-A", staDnsOutNatChain4, "-p", "tcp", "-d", synthSlots[i], "--dport", "53", "-j", "DNAT", "--to-destination", srv+":53")
		}
		if runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-C", "OUTPUT", "-j", staDnsOutNatChain4) != nil {
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-I", "OUTPUT", "1", "-j", staDnsOutNatChain4)
		}
	}
	if len(blockedPub) > 0 {
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-N", staDnsBlockOutChain4)
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-F", staDnsBlockOutChain4)
		for _, pub := range blockedPub {
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-A", staDnsBlockOutChain4, "-o", "wlan0", "-p", "udp", "-d", pub, "--dport", "53", "-j", "REJECT", "--reject-with", "icmp-port-unreachable")
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-A", staDnsBlockOutChain4, "-o", "wlan0", "-p", "tcp", "-d", pub, "--dport", "53", "-j", "REJECT", "--reject-with", "tcp-reset")
		}
		if runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-C", "OUTPUT", "-j", staDnsBlockOutChain4) != nil {
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "filter", "-I", "OUTPUT", "1", "-j", staDnsBlockOutChain4)
		}
	} else {
		deleteChain(ctx, "/system/bin/iptables", "filter", "OUTPUT", staDnsBlockOutChain4)
	}
	// VPN-OFF DNS redirect at END of PREROUTING (so U30VPND4NAT at pos 1 always wins when VPN is ON).
	if len(mappedDhcp) > 0 {
		primaryDNS := mappedDhcp[0]
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-N", staDnsNatChain4)
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-F", staDnsNatChain4)
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-A", staDnsNatChain4, "-i", "br0", "-p", "udp", "--dport", "53", "-j", "DNAT", "--to-destination", primaryDNS+":53")
		_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-A", staDnsNatChain4, "-i", "br0", "-p", "tcp", "--dport", "53", "-j", "DNAT", "--to-destination", primaryDNS+":53")
		if runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-C", "PREROUTING", "-j", staDnsNatChain4) != nil {
			_ = runIptables(ctx, "/system/bin/iptables", "-t", "nat", "-A", "PREROUTING", "-j", staDnsNatChain4)
		}
	}
	return nil
}

func buildUdhcpcHookScript(leaseFile string, applyLive bool) string {
	var b strings.Builder
	b.WriteString("#!/system/bin/sh\n")
	b.WriteString("LEASE_FILE='" + leaseFile + "'\n")
	b.WriteString("mask_to_prefix() {\n")
	b.WriteString("  if [ -n \"$mask\" ] && [ \"$mask\" -ge 1 ] 2>/dev/null && [ \"$mask\" -le 32 ] 2>/dev/null; then\n")
	b.WriteString("    echo \"$mask\"; return\n")
	b.WriteString("  fi\n")
	b.WriteString("  echo \"${subnet:-255.255.255.0}\" | awk -F. '{n=0;for(i=1;i<=4;i++){v=$i+0;for(b=128;b>=1;b=int(b/2)){if(v>=b){n++;v-=b}}} print (n>0&&n<=32)?n:24}'\n")
	b.WriteString("}\n")
	b.WriteString("is_br0_conflict() {\n")
	b.WriteString("  case \"$1\" in 192.168.0.*) return 0 ;; *) return 1 ;; esac\n")
	b.WriteString("}\n")
	b.WriteString("is_br0_prefix_conflict() {\n")
	b.WriteString("  awk -v ip=\"$1\" -v pfx=\"${2:-24}\" 'BEGIN{n=split(ip,o,\".\");if(n!=4)exit 1;for(i=1;i<=4;i++){if(o[i]!~/^[0-9]+$/||o[i]+0<0||o[i]+0>255)exit 1}p=pfx+0;if(p<1||p>32)p=24;m=(p<24)?p:24;div=1;for(i=0;i<32-m;i++)div*=2;u=o[1]*16777216+o[2]*65536+o[3]*256+o[4];t=192*16777216+168*65536;exit (int(u/div)==int(t/div))?0:1}'\n")
	b.WriteString("}\n")
	if applyLive {
		// Never flush table 20132 wholesale: keep unreachable default metric 32760 pinned
		// at all times so lease changes or expiry can never fall through to SIM cellular.
		b.WriteString("clear_wlan0_routes() {\n")
		b.WriteString("  /system/bin/ip -4 route replace unreachable default table " + staRouteTable + " metric 32760 2>/dev/null || true\n")
		b.WriteString("  /system/bin/ip -4 route del default table " + staRouteTable + " metric 10 2>/dev/null || true\n")
		b.WriteString("  /system/bin/ip -4 route show table " + staRouteTable + " dev wlan0 2>/dev/null | while read -r r; do\n")
		b.WriteString("    [ -n \"$r\" ] || continue\n")
		b.WriteString("    /system/bin/ip -4 route del $r table " + staRouteTable + " 2>/dev/null || true\n")
		b.WriteString("  done\n")
		b.WriteString("}\n")
	}
	b.WriteString("case \"$1\" in\n")
	b.WriteString("  bound|renew)\n")
	b.WriteString("    [ -n \"$ip\" ] || exit 0\n")
	b.WriteString("    gw=\"${router%% *}\"\n")
	b.WriteString("    d1=\"\"; d2=\"\"\n")
	b.WriteString("    for tok in $dns; do\n")
	b.WriteString("      [ -n \"$tok\" ] || continue\n")
	b.WriteString("      if is_br0_conflict \"$tok\"; then continue; fi\n")
	b.WriteString("      if [ -z \"$d1\" ]; then d1=\"$tok\"\n")
	b.WriteString("      elif [ \"$tok\" != \"$d1\" ] && [ -z \"$d2\" ]; then d2=\"$tok\"; break\n")
	b.WriteString("      fi\n")
	b.WriteString("    done\n")
	b.WriteString("    if [ -z \"$d1\" ] && [ -n \"$gw\" ] && ! is_br0_conflict \"$gw\"; then d1=\"$gw\"; fi\n")
	b.WriteString("    pfx=$(mask_to_prefix)\n")
	if applyLive {
		// Keep the initial probe ranking only when the lease still advertises
		// exactly the same resolver list and router. A shared server in A/B
		// and B/C is insufficient to retain the entire previous mapping.
		b.WriteString("    previous_dns=$(awk '/^dns=/{print substr($0,5)}' \"$LEASE_FILE\" 2>/dev/null)\n")
		b.WriteString("    previous_gw=$(awk '/^router=/{print substr($0,8)}' \"$LEASE_FILE\" 2>/dev/null)\n")
		b.WriteString("    same_dns=0; [ \"$previous_dns\" = \"${dns:-}\" ] && [ \"$previous_gw\" = \"$gw\" ] && same_dns=1\n")
		b.WriteString("    if is_br0_prefix_conflict \"$ip\" \"$pfx\" || is_br0_conflict \"$gw\"; then\n")
		b.WriteString("      clear_wlan0_routes\n")
		b.WriteString("      /system/bin/ip -4 addr flush dev wlan0 2>/dev/null || true\n")
		b.WriteString("      rm -f \"$LEASE_FILE\"\n")
		b.WriteString("      exit 0\n")
		b.WriteString("    fi\n")
	}
	b.WriteString("    printf 'ip=%s\\nsubnet=%s\\nrouter=%s\\ndns=%s\\n' \"$ip\" \"${subnet:-255.255.255.0}\" \"$gw\" \"${dns:-}\" > \"${LEASE_FILE}.tmp\"\n")
	b.WriteString("    mv -f \"${LEASE_FILE}.tmp\" \"$LEASE_FILE\"\n")
	if applyLive {
		b.WriteString("    [ -n \"$gw\" ] || exit 0\n")
		b.WriteString("    same_ip=0; same_rt=0\n")
		b.WriteString("    /system/bin/ip -4 addr show dev wlan0 2>/dev/null | grep -Fq \"inet ${ip}/${pfx} \" && same_ip=1\n")
		b.WriteString("    /system/bin/ip -4 route show table " + staRouteTable + " 2>/dev/null | grep -Fq \"default via ${gw} dev wlan0\" && /system/bin/ip -4 route show table " + staRouteTable + " 2>/dev/null | grep -Fq \"src ${ip}\" && /system/bin/ip -4 route show table " + staRouteTable + " 2>/dev/null | grep -Fq \"unreachable default\" && same_rt=1\n")
		b.WriteString("    if [ \"$same_ip\" != 1 ] || [ \"$same_rt\" != 1 ]; then\n")
		b.WriteString("      /system/bin/ip -4 route replace unreachable default table " + staRouteTable + " metric 32760 2>/dev/null || true\n")
		b.WriteString("      /system/bin/ip -4 addr flush dev wlan0 2>/dev/null || true\n")
		b.WriteString("      /system/bin/ip -4 addr add \"${ip}/${pfx}\" dev wlan0 2>/dev/null || exit 0\n")
		b.WriteString("      link_net=$(/system/bin/ip -4 route show dev wlan0 scope link 2>/dev/null | awk 'NR==1{print $1}')\n")
		b.WriteString("      if [ -n \"$link_net\" ]; then\n")
		b.WriteString("        /system/bin/ip -4 route replace \"$link_net\" dev wlan0 src \"$ip\" table " + staRouteTable + " 2>/dev/null || true\n")
		b.WriteString("      fi\n")
		b.WriteString("      /system/bin/ip -4 route replace default via \"$gw\" dev wlan0 src \"$ip\" metric 10 table " + staRouteTable + " 2>/dev/null || true\n")
		b.WriteString("      /system/bin/ip -4 route show table " + staRouteTable + " dev wlan0 2>/dev/null | while read -r r; do\n")
		b.WriteString("        case \"$r\" in \"\"|default\\ *|\"${link_net} \"*) continue ;; esac\n")
		b.WriteString("        /system/bin/ip -4 route del $r table " + staRouteTable + " 2>/dev/null || true\n")
		b.WriteString("      done\n")
		b.WriteString("    fi\n")
		b.WriteString("    if [ -n \"$d1\" ] && ! is_br0_conflict \"$d1\"; then\n")
		b.WriteString("      cur_out=$(/system/bin/iptables -w 2 -t nat -S " + staDnsOutNatChain4 + " 2>/dev/null || true)\n")
		b.WriteString("      keep_out=0\n")
		b.WriteString("      printf '%s' \"$cur_out\" | grep -Fq -- \"--to-destination ${d1}:53\" && keep_out=1\n")
		b.WriteString("      [ -n \"$d2\" ] && printf '%s' \"$cur_out\" | grep -Fq -- \"--to-destination ${d2}:53\" && keep_out=1\n")
		b.WriteString("      if [ \"$same_dns\" != 1 ] || [ \"$keep_out\" != 1 ]; then\n")
		b.WriteString("        /system/bin/iptables -w 2 -t nat -N " + staDnsOutNatChain4 + " 2>/dev/null || true\n")
		b.WriteString("        /system/bin/iptables -w 2 -t nat -F " + staDnsOutNatChain4 + " 2>/dev/null || true\n")
		b.WriteString("        /system/bin/iptables -w 2 -t nat -A " + staDnsOutNatChain4 + " -p udp -d " + staSynthDNS1 + " --dport 53 -j DNAT --to-destination \"${d1}:53\" 2>/dev/null || true\n")
		b.WriteString("        /system/bin/iptables -w 2 -t nat -A " + staDnsOutNatChain4 + " -p tcp -d " + staSynthDNS1 + " --dport 53 -j DNAT --to-destination \"${d1}:53\" 2>/dev/null || true\n")
		b.WriteString("        if [ -n \"$d2\" ] && ! is_br0_conflict \"$d2\"; then\n")
		b.WriteString("          /system/bin/iptables -w 2 -t nat -A " + staDnsOutNatChain4 + " -p udp -d " + staSynthDNS2 + " --dport 53 -j DNAT --to-destination \"${d2}:53\" 2>/dev/null || true\n")
		b.WriteString("          /system/bin/iptables -w 2 -t nat -A " + staDnsOutNatChain4 + " -p tcp -d " + staSynthDNS2 + " --dport 53 -j DNAT --to-destination \"${d2}:53\" 2>/dev/null || true\n")
		b.WriteString("        fi\n")
		b.WriteString("        /system/bin/iptables -w 2 -t nat -C OUTPUT -j " + staDnsOutNatChain4 + " 2>/dev/null || /system/bin/iptables -w 2 -t nat -I OUTPUT 1 -j " + staDnsOutNatChain4 + " 2>/dev/null || true\n")
		b.WriteString("        /system/bin/iptables -w 2 -t filter -F " + staDnsBlockOutChain4 + " 2>/dev/null || true\n")
		b.WriteString("      fi\n")
		b.WriteString("      if /system/bin/iptables -w 2 -t nat -S " + staDnsNatChain4 + " >/dev/null 2>&1; then\n")
		b.WriteString("        cur_dnat=$(/system/bin/iptables -w 2 -t nat -S " + staDnsNatChain4 + " 2>/dev/null)\n")
		b.WriteString("        keep_cur=0\n")
		b.WriteString("        printf '%s' \"$cur_dnat\" | grep -Fq -- \"--to-destination ${d1}:53\" && keep_cur=1\n")
		b.WriteString("        [ -n \"$d2\" ] && printf '%s' \"$cur_dnat\" | grep -Fq -- \"--to-destination ${d2}:53\" && keep_cur=1\n")
		b.WriteString("        if [ \"$same_dns\" != 1 ] || [ \"$keep_cur\" != 1 ]; then\n")
		b.WriteString("          /system/bin/iptables -w 2 -t nat -F " + staDnsNatChain4 + " 2>/dev/null || true\n")
		b.WriteString("          /system/bin/iptables -w 2 -t nat -A " + staDnsNatChain4 + " -i br0 -p udp --dport 53 -j DNAT --to-destination \"${d1}:53\" 2>/dev/null || true\n")
		b.WriteString("          /system/bin/iptables -w 2 -t nat -A " + staDnsNatChain4 + " -i br0 -p tcp --dport 53 -j DNAT --to-destination \"${d1}:53\" 2>/dev/null || true\n")
		b.WriteString("        fi\n")
		b.WriteString("      fi\n")
		b.WriteString("    fi\n")
	}
	b.WriteString("    ;;\n")
	if applyLive {
		b.WriteString("  nak|leasefail)\n")
		b.WriteString("    clear_wlan0_routes\n")
		b.WriteString("    /system/bin/ip -4 addr flush dev wlan0 2>/dev/null || true\n")
		b.WriteString("    /system/bin/iptables -w 2 -t nat -F " + staDnsOutNatChain4 + " 2>/dev/null || true\n")
		b.WriteString("    /system/bin/iptables -w 2 -t filter -F " + staDnsBlockOutChain4 + " 2>/dev/null || true\n")
		b.WriteString("    rm -f \"$LEASE_FILE\"\n")
		b.WriteString("    ;;\n")
	}
	b.WriteString("esac\n")
	return b.String()
}

func acquireDhcpAndRoute(ctx context.Context) (dhcpLease, error) {
	if err := os.MkdirAll(staWorkDir, 0700); err != nil {
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	// Stop any prior background udhcpc first and isolate each probe lease file so an
	// outgoing renew daemon can never race with the newly probed lease.
	stopStaUdhcpc()
	rnd := make([]byte, 6)
	_, _ = rand.Read(rnd)
	probeLeaseFile := filepath.Join(staWorkDir, "probe-"+hex.EncodeToString(rnd)+".env")
	defer os.Remove(probeLeaseFile)
	leaseFile := filepath.Join(staWorkDir, "lease.env")
	probeScript := filepath.Join(staWorkDir, "udhcpc-probe.sh")
	renewScript := filepath.Join(staWorkDir, "udhcpc-renew.sh")
	_ = os.Remove(leaseFile)
	if err := atomicWrite(probeScript, []byte(buildUdhcpcHookScript(probeLeaseFile, false)), 0700); err != nil {
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	if err := atomicWrite(renewScript, []byte(buildUdhcpcHookScript(leaseFile, true)), 0700); err != nil {
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	c, cancel := context.WithTimeout(ctx, 16*time.Second)
	defer cancel()
	_ = exec.CommandContext(c, busyboxPath, "udhcpc", "-i", "wlan0", "-n", "-q", "-t", "6", "-T", "2", "-f", "-s", probeScript).Run()
	raw, err := readBounded(probeLeaseFile, 4096)
	if err != nil {
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	lease, ok := parseLeaseEnv(string(raw))
	if !ok {
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	if err = applyStaLease(ctx, lease); err != nil {
		return dhcpLease{}, err
	}
	if err := atomicWrite(leaseFile, raw, 0600); err != nil {
		clearStaLeaseOnly(ctx)
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	// Start lightweight background renew daemon requesting the active IP (-r) so lease renewals
	// preserve zero-disruption continuity and live-update wlan0 + table 20132 if IP/gateway changes.
	renewCmd := exec.Command(busyboxPath, "udhcpc", "-i", "wlan0", "-r", lease.IP, "-b", "-p", filepath.Join(staWorkDir, "udhcpc.pid"), "-s", renewScript)
	detach(renewCmd)
	if err := renewCmd.Start(); err != nil {
		// Preserve STA no-fallback policy instead of tearing back to SIM cellular.
		clearStaLeaseOnly(ctx)
		return dhcpLease{}, fail("wifi_connect_failed")
	}
	if renewCmd.Process != nil {
		_ = renewCmd.Process.Release()
	}
	return lease, nil
}

func disableWifiSTA(ctx context.Context) error {
	if !staOwned() {
		if isWpaStaReady() {
			return fail("wifi_network_conflict")
		}
		return nil
	}
	stopStaUdhcpc()
	_, _ = wpaCtrlRequest(wpaGlobalSock, "INTERFACE_REMOVE wlan0", 2*time.Second)
	_ = runTool(ctx, 5*time.Second, "/system/bin/setprop", "ctl.stop", "wpa_supplicant")
	// Flush both IPv4/IPv6 addresses and force wlan0 DOWN BEFORE disarming the inbound shield.
	_ = runTool(ctx, 2*time.Second, "/system/bin/ip", "addr", "flush", "dev", "wlan0")
	_ = runTool(ctx, 2*time.Second, "/system/bin/ip", "link", "set", "wlan0", "down")
	downConfirmed := false
	deadline := time.Now().Add(2500 * time.Millisecond)
	for time.Now().Before(deadline) {
		up, known := isNetUp("wlan0")
		if known && !up && wlan0IPv4() == "" && !isWpaStaReady() {
			downConfirmed = true
			break
		}
		_ = runTool(ctx, 1*time.Second, "/system/bin/ip", "link", "set", "wlan0", "down")
		time.Sleep(200 * time.Millisecond)
	}
	if !downConfirmed {
		// Fail closed: keep inbound shield armed and refuse to bridge a still-active wlan0 into br0.
		return fail("wifi_sta_failed")
	}
	teardownStaRoutes(ctx)
	disarmStaFirewall(ctx)
	// Best-effort re-enslave: aicwf_sdio refuses `master br0` (EOPNOTSUPP) while wlan0
	// is still in nl80211 STA type; stock hostapd (switchWiFiModule=1) re-enslaves it
	// automatically when switching back to AP mode.
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "link", "set", "wlan0", "master", "br0")
	return staRelease()
}

func enterWifiSTAMode(ctx context.Context) (message string, resultErr error) {
	usbUp, ok := isUsbTetherUp()
	if !ok || !usbUp {
		return "", fail("usb_required_for_wifi_sta")
	}
	if err := staPrepare(ctx); err != nil {
		return "", err
	}
	restore := isWifiAPRunning()
	if restore {
		if err := setWifiAP(ctx, false); err != nil {
			_ = staRelease()
			return "", err
		}
	}
	// Roll back under a fresh context. If the radio cannot be confirmed down,
	// leave protection in place and never bridge an active external connection.
	defer func() {
		if resultErr == nil {
			return
		}
		recovery, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if err := staDisableFn(recovery); err != nil {
			resultErr = fail("rollback_failed")
			return
		}
		if restore {
			if err := setWifiAP(recovery, true); err != nil {
				resultErr = fail("rollback_failed")
			}
		}
	}()
	// Detach wlan0 from br0 (ZTE leaves wlan0 enslaved while down) and arm inbound firewall +
	// no-SIM-fallback policy BEFORE bringing radio up. Any error routes through staDisableFn
	// so inbound protection is never disarmed while wlan0 might still be live.
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "link", "set", "wlan0", "nomaster")
	if staWlanInBridge() {
		return "", fail("wifi_sta_failed")
	}
	if err := armStaFirewall(ctx); err != nil {
		return "", fail("wifi_sta_failed")
	}
	if err := ensureStaNoFallbackPolicy(ctx); err != nil {
		return "", fail("wifi_sta_failed")
	}
	_ = staToolRun(ctx, 2*time.Second, "/system/bin/ip", "addr", "flush", "dev", "wlan0")
	if err := staToolRun(ctx, 3*time.Second, "/system/bin/ip", "link", "set", "wlan0", "up"); err != nil {
		return "", fail("wifi_sta_failed")
	}

	if rep, err := wpaCtrlRequest(wpaGlobalSock, "PING", 1000*time.Millisecond); err != nil || strings.TrimSpace(rep) != "PONG" {
		_ = runTool(ctx, 4*time.Second, "/system/bin/setprop", "ctl.start", "wpa_supplicant")
		ready := false
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if r, e := wpaCtrlRequest(wpaGlobalSock, "PING", 800*time.Millisecond); e == nil && strings.TrimSpace(r) == "PONG" {
				ready = true
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if !ready {
			return "", fail("wifi_sta_failed")
		}
	}

	if !isWpaStaReady() {
		addCmd := "INTERFACE_ADD wlan0\t" + wpaConfPath + "\tnl80211\t" + wpaCtrlDir
		rep, err := wpaCtrlRequest(wpaGlobalSock, addCmd, 4*time.Second)
		if err != nil || !strings.HasPrefix(strings.TrimSpace(rep), "OK") {
			return "", fail("wifi_sta_failed")
		}
		ready := false
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if isWpaStaReady() {
				ready = true
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if !ready {
			return "", fail("wifi_sta_failed")
		}
	}

	// If a saved network auto-associates within 3s, obtain DHCP & activate STA route automatically.
	autoDeadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(autoDeadline) {
		if st, err := wpaCtrlRequest(wpaIfaceSock, "STATUS", 1500*time.Millisecond); err == nil {
			state, ssid, _ := parseWpaStatus(st)
			if state == "COMPLETED" {
				lease, dhcpErr := acquireDhcpAndRoute(ctx)
				if dhcpErr != nil {
					if ErrorCode(dhcpErr) == "wifi_subnet_conflict" {
						return "", dhcpErr
					}
					break
				}
				return "已进入外接 Wi-Fi 模式（已自动连接「" + ssid + "」，IP " + lease.IP + "，入站已隔离）", nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return "已进入外接 Wi-Fi 模式（防火墙已隔离入站），请扫描并连接 Wi-Fi", nil
}

var staDisableFn = disableWifiSTA

func switchUplink(ctx context.Context, target string, restoreAp bool) (string, error) {
	if target == UplinkWifiSTA {
		return enterWifiSTAMode(ctx)
	}
	if target != UplinkCellular {
		return "", fail("invalid_request")
	}
	if restoreAp {
		if _, err := wifiApAuth(); err != nil {
			return "", err
		}
	} else {
		usbUp, ok := isUsbTetherUp()
		if !ok || !usbUp {
			return "", fail("usb_required_for_wifi_off")
		}
	}
	if !staOwned() {
		return "", fail("wifi_sta_disabled")
	}
	if err := staDisableFn(ctx); err != nil {
		return "", err
	}
	if restoreAp {
		if err := setWifiAP(ctx, true); err != nil {
			return "", fail("wifi_control_failed")
		}
		return "已退出外接模式并恢复 Wi-Fi 热点，请确认蜂窝信号", nil
	}
	return "已退出外接模式（纯 USB 有线），请确认蜂窝信号", nil
}

func scanWifiSTA(ctx context.Context) ([]WifiScanItem, error) {
	usbUp, ok := isUsbTetherUp()
	if !ok || !usbUp {
		return nil, fail("usb_required_for_wifi_sta")
	}
	if !staOwned() || !isWpaStaReady() {
		return nil, fail("wifi_sta_disabled")
	}
	_, _ = wpaCtrlRequest(wpaIfaceSock, "SCAN", 3*time.Second)
	select {
	case <-ctx.Done():
		return nil, fail("wifi_scan_failed")
	case <-time.After(3000 * time.Millisecond):
	}
	raw, err := wpaCtrlRequest(wpaIfaceSock, "SCAN_RESULTS", 4*time.Second)
	if err != nil {
		return nil, fail("wifi_scan_failed")
	}
	return parseWpaScanResults(raw), nil
}

func connectWifiSTA(ctx context.Context, ssid, security, identity, password, eapMethod string) (string, error) {
	if security == "eap" {
		return "", fail("wifi_eap_unsupported")
	}
	if !validWifiConnectFields(ssid, security, identity, password, eapMethod) {
		return "", fail("invalid_request")
	}
	usbUp, ok := isUsbTetherUp()
	if !ok || !usbUp {
		return "", fail("usb_required_for_wifi_sta")
	}
	if !isWpaStaReady() {
		if _, err := enterWifiSTAMode(ctx); err != nil {
			return "", err
		}
	} else if !staOwned() {
		return "", fail("wifi_network_conflict")
	} else if err := armStaFirewall(ctx); err != nil {
		return "", fail("wifi_sta_failed")
	}

	// Preserve the previous credentials until the replacement has a lease.
	var oldIDs []int
	if listed, err := wpaCtrlRequest(wpaIfaceSock, "LIST_NETWORKS", 2*time.Second); err == nil {
		for _, n := range parseWpaSavedNetworks(listed) {
			if n.SSID == ssid {
				oldIDs = append(oldIDs, n.ID)
			}
		}
	}

	idRaw, err := wpaCtrlRequest(wpaIfaceSock, "ADD_NETWORK", 2*time.Second)
	if err != nil {
		return "", fail("wifi_connect_failed")
	}
	netID, err := strconv.Atoi(strings.TrimSpace(idRaw))
	if err != nil || netID < 0 {
		return "", fail("wifi_connect_failed")
	}
	idStr := strconv.Itoa(netID)
	cleanupBad := func() {
		_, _ = wpaCtrlRequest(wpaIfaceSock, "REMOVE_NETWORK "+idStr, 2*time.Second)
		// Re-enable previously saved networks so a failed connect attempt does not strand wlan0.
		_, _ = wpaCtrlRequest(wpaIfaceSock, "ENABLE_NETWORK all", 2*time.Second)
		_, _ = wpaCtrlRequest(wpaIfaceSock, "RECONNECT", 2*time.Second)
	}
	setParam := func(k, v string) bool {
		r, e := wpaCtrlRequest(wpaIfaceSock, "SET_NETWORK "+idStr+" "+k+" "+v, 2*time.Second)
		return e == nil && strings.HasPrefix(strings.TrimSpace(r), "OK")
	}

	// Hex SSID handles spaces, quotes, and UTF-8 Chinese characters safely.
	if !setParam("ssid", ssidToHex(ssid)) {
		cleanupBad()
		return "", fail("wifi_connect_failed")
	}
	_ = setParam("scan_ssid", "1")
	switch security {
	case "open":
		if !setParam("key_mgmt", "NONE") {
			cleanupBad()
			return "", fail("wifi_connect_failed")
		}
	case "owe":
		if !setParam("key_mgmt", "OWE") {
			cleanupBad()
			return "", fail("wifi_connect_failed")
		}
		_ = setParam("ieee80211w", "2")
	case "wpa3":
		if !setParam("key_mgmt", "SAE") || !setParam("psk", quoteWpaString(password)) {
			cleanupBad()
			return "", fail("wifi_connect_failed")
		}
		_ = setParam("ieee80211w", "2")
	default: // wpa2 (also compatible with WPA2/WPA3 transition routers)
		if !setParam("key_mgmt", "WPA-PSK") || !setParam("psk", quoteWpaString(password)) {
			cleanupBad()
			return "", fail("wifi_connect_failed")
		}
	}

	_, _ = wpaCtrlRequest(wpaIfaceSock, "ENABLE_NETWORK "+idStr, 2*time.Second)
	if r, e := wpaCtrlRequest(wpaIfaceSock, "SELECT_NETWORK "+idStr, 3*time.Second); e != nil || !strings.HasPrefix(strings.TrimSpace(r), "OK") {
		cleanupBad()
		return "", fail("wifi_connect_failed")
	}

	associated := false
	connSSID := ""
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if st, e := wpaCtrlRequest(wpaIfaceSock, "STATUS", 1500*time.Millisecond); e == nil {
			state, s, _, gotID, hasID := parseWpaStatusFull(st)
			if state == "COMPLETED" && matchesTargetWifiNetwork(s, gotID, hasID, ssid, netID) {
				associated = true
				connSSID = s
				break
			}
		}
		select {
		case <-ctx.Done():
			cleanupBad()
			return "", fail("wifi_connect_failed")
		case <-time.After(500 * time.Millisecond):
		}
	}
	if !associated {
		cleanupBad()
		return "", fail("wifi_connect_failed")
	}

	lease, err := acquireDhcpAndRoute(ctx)
	if err != nil {
		cleanupBad()
		if ErrorCode(err) == "wifi_subnet_conflict" {
			clearStaLeaseOnly(ctx)
			return "", err
		}
		return "", fail("wifi_connect_failed")
	}
	for _, old := range oldIDs {
		if old != netID {
			_, _ = wpaCtrlRequest(wpaIfaceSock, "REMOVE_NETWORK "+strconv.Itoa(old), 2*time.Second)
		}
	}
	if r, e := wpaCtrlRequest(wpaIfaceSock, "SAVE_CONFIG", 2*time.Second); e != nil || strings.TrimSpace(r) != "OK" {
		return "外接 Wi-Fi 已连接，但未能保存配置", nil
	}
	label := connSSID
	if label == "" {
		label = sanitizeSSID(ssid)
	}
	return "已连接外接 Wi-Fi「" + label + "」（IP " + lease.IP + "，防火墙已隔离入站）", nil
}

func forgetWifiSTA(ctx context.Context, networkID int) error {
	if !staOwned() || !isWpaStaReady() {
		return fail("wifi_sta_disabled")
	}
	r, err := wpaCtrlRequest(wpaIfaceSock, "REMOVE_NETWORK "+strconv.Itoa(networkID), 3*time.Second)
	if err != nil || !strings.HasPrefix(strings.TrimSpace(r), "OK") {
		return fail("wifi_forget_failed")
	}
	_, _ = wpaCtrlRequest(wpaIfaceSock, "SAVE_CONFIG", 2*time.Second)
	if st, e := wpaCtrlRequest(wpaIfaceSock, "STATUS", 1500*time.Millisecond); e == nil {
		state, _, _ := parseWpaStatus(st)
		if state != "COMPLETED" {
			// Clear only the dropped wlan0 lease; keep pref 9501 -> unreachable default active
			// so forgetting a Wi-Fi network never silently falls back to SIM cellular data.
			clearStaLeaseOnly(ctx)
		}
	}
	return nil
}

func (m *Manager) saveWifiScan(items []WifiScanItem) error {
	raw, err := json.Marshal(wifiScanDisk{ScannedAt: m.Now().UnixMilli(), Items: items})
	if err != nil {
		return fail("storage_failed")
	}
	return atomicWrite(m.webPath("wifi-scan.json"), raw, 0600)
}

func (m *Manager) readWifiScan() []WifiScanItem {
	b, err := readBounded(m.webPath("wifi-scan.json"), 65536)
	if err != nil {
		return nil
	}
	var disk wifiScanDisk
	if json.Unmarshal(b, &disk) != nil {
		return nil
	}
	if m.Now().UnixMilli()-disk.ScannedAt > wifiScanCacheTTL.Milliseconds() {
		return nil
	}
	return disk.Items
}
