package manager

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const staMarker = BasePath + "/web/sta-boot"

var (
	staPrepare = prepareSTA
	staOwned   = ownsSTA
	staRelease = releaseSTA
)

// An old boot must never authorize cleanup of a new network configuration.
func ownsSTA() bool {
	boot, ok := readTrimmedFile("/proc/sys/kernel/random/boot_id")
	if !ok || boot == "" {
		return false
	}
	data, err := readBounded(staMarker, 128)
	return err == nil && string(data) == boot
}

func releaseSTA() error {
	if err := os.Remove(staMarker); err != nil && !os.IsNotExist(err) {
		return fail("storage_failed")
	}
	return syncDir(filepath.Dir(staMarker))
}

// Check both reserved priorities, every reference to our routing table, and
// previously installed chains before changing a radio or a routing policy.
func checkStaResources(ctx context.Context) error {
	rules, err := staToolOutput(ctx, 3*time.Second, "/system/bin/ip", "-4", "rule", "show")
	if err != nil || len(rules) == 0 {
		return fail("wifi_sta_unsupported")
	}
	routes, err := staToolOutput(ctx, 3*time.Second, "/system/bin/ip", "-4", "route", "show", "table", "all")
	if err != nil {
		return fail("wifi_sta_unsupported")
	}
	for _, line := range strings.Split(string(rules)+"\n"+string(routes), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == staRulePrefMain+":" || fields[0] == staRulePrefLan+":" {
			return fail("wifi_network_conflict")
		}
		for i := 1; i < len(fields); i++ {
			if fields[i] == staRouteTable && (fields[i-1] == "table" || fields[i-1] == "lookup") {
				return fail("wifi_network_conflict")
			}
		}
	}
	for _, spec := range [][2]string{{"/system/bin/iptables", "filter"}, {"/system/bin/ip6tables", "filter"}, {"/system/bin/iptables", "nat"}} {
		dump, err := staIptablesOutput(ctx, spec[0], "-t", spec[1], "-S")
		if err != nil || len(dump) == 0 {
			return fail("wifi_sta_unsupported")
		}
		for _, f := range strings.Fields(string(dump)) {
			switch f {
			case staFirewallChain4, staFirewallChain6, staForwardChain4, staNatChain4, staDnsNatChain4, staDnsOutNatChain4, staDnsBlockOutChain4:
				return fail("wifi_network_conflict")
			}
		}
	}
	return nil
}

// The stock supplicant creates its sockets when started. The new community
// configuration directory does not need to exist on first use.
func prepareSTA(ctx context.Context) error {
	if _, err := wifiApAuth(); err != nil {
		return err
	}
	if staOwned() || isWpaStaReady() {
		return fail("wifi_network_conflict")
	}
	for _, path := range []string{"/sys/class/net/br0", "/sys/class/net/wlan0", filepath.Dir(wpaConfDir)} {
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			return fail("wifi_sta_unsupported")
		}
	}
	if _, known := wifiApNetUp("wlan0"); !known {
		return fail("wifi_sta_unsupported")
	}
	for _, tool := range []string{"/system/bin/ip", "/system/bin/iptables", "/system/bin/ip6tables", "/system/bin/sh", "/system/bin/setprop", "/system/bin/getprop", "/system/bin/awk", "/system/bin/grep", busyboxPath} {
		info, err := os.Stat(tool)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 || !ownedRoot(info) || info.Mode().Perm()&0022 != 0 {
			return fail("wifi_sta_unsupported")
		}
	}
	applets, err := staToolOutput(ctx, 3*time.Second, busyboxPath, "--list")
	if err != nil || !strings.Contains("\n"+string(applets)+"\n", "\nudhcpc\n") {
		return fail("wifi_sta_unsupported")
	}
	svc, err := staToolOutput(ctx, 2*time.Second, "/system/bin/getprop", "init.svc.wpa_supplicant")
	if err != nil || strings.TrimSpace(string(svc)) == "" {
		if _, e := os.Stat("/vendor/bin/hw/wpa_supplicant"); e != nil {
			if _, e = os.Stat("/vendor/bin/wpa_supplicant"); e != nil {
				return fail("wifi_sta_unsupported")
			}
		}
	}
	if err := checkStaResources(ctx); err != nil {
		return err
	}
	boot, ok := readTrimmedFile("/proc/sys/kernel/random/boot_id")
	if !ok || boot == "" {
		return fail("wifi_sta_unsupported")
	}
	if err := ensureWpaConfFile(); err != nil {
		return fail("wifi_sta_unsupported")
	}
	return atomicWrite(staMarker, []byte(boot), 0600)
}
