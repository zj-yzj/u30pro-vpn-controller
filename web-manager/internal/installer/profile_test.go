package installer

import (
	"context"
	"os"
	"strings"
	"testing"
)

// Use real Android package-filter semantics in the normal lifecycle fixture.
// The installer stays installed throughout prepare, boot, reentry and removal.
func TestControllerAndInstallerCoexist(t *testing.T) {
	ctx := context.Background()
	e, h, fs, mod := fixtureEngine(t)
	h.installerUID = "10567"
	preparedFixture(t, e, fs, mod)
	if _, err := e.Prepare(ctx, mod); err != nil {
		t.Fatal("installer mistaken for controller", err)
	}
	for n := 0; n < 2; n++ {
		if _, err := e.Boot(ctx, mod); err != nil {
			t.Fatal("controller and installer should coexist", err)
		}
	}
	if err := e.packageAbsent(ctx); ErrorCode(err) != "existing_package" {
		t.Fatal("existing controller must still block fresh installation", err)
	}
	h.installerUID = h.uid
	if _, err := e.Boot(ctx, mod); ErrorCode(err) != "package_mismatch" {
		t.Fatal("shared UID accepted", err)
	}
	h.installerUID = "10567"
	if r, err := e.Uninstall(ctx, mod); err != nil || !r.Complete || h.installed {
		t.Fatal("installer blocked controller removal", err)
	}
}

// Override one read-only host response. All other operations keep the normal
// simulated package, network and filesystem state.
type snapshotHost struct {
	Host
	command, extra string
	replace        bool
}

func (h snapshotHost) Run(ctx context.Context, tool string, args ...string) ([]byte, error) {
	data, err := h.Host.Run(ctx, tool, args...)
	if err != nil || tool+" "+strings.Join(args, " ") != h.command {
		return data, err
	}
	if h.replace {
		return []byte(h.extra), nil
	}
	return append(data, h.extra...), nil
}

func TestAmbiguousPackageReplyIsRejected(t *testing.T) {
	e, h, _, _ := fixtureEngine(t)
	const controller = "package:" + PackageName + " uid:10123\n"
	for _, bad := range []string{
		controller + controller,
		"package:" + PackageName + " uid:broken\n",
		controller + "unexpected output\n",
		"package:" + PackageName + ".installer uid:1234 extra\n",
	} {
		e.host = snapshotHost{h, "/system/bin/cmd package list packages -U " + PackageName, bad, true}
		if err := e.packageAbsent(context.Background()); ErrorCode(err) != "package_mismatch" {
			t.Fatalf("unsafe package reply accepted: %v", err)
		}
	}
}

const (
	rulesCmd   = "/system/bin/ip -4 rule show"
	routesCmd  = "/system/bin/ip -4 route show table all"
	filter4Cmd = "/system/bin/iptables -w 1 -t filter -S"
	filter6Cmd = "/system/bin/ip6tables -w 1 -t filter -S"
	natCmd     = "/system/bin/iptables -w 1 -t nat -S"
)

func TestProfileRejectsReservedNetworkObjects(t *testing.T) {
	e, h, _, mod := fixtureEngine(t)
	for _, c := range []struct{ command, line string }{
		{rulesCmd, "9490: from all lookup main"},
		{rulesCmd, "9491: from all lookup main"},
		{rulesCmd, "9500: from all lookup main"},
		{rulesCmd, "9501: from all lookup main"},
		{rulesCmd, "9998: from all lookup 20132"},
		{rulesCmd, "9998: from all lookup 20131"},
		{routesCmd, "unreachable default table 20132 metric 32760"},
		{filter4Cmd, "-N U30VPNO4OUTPUT"},
		{filter6Cmd, "-N U30VPNO6OUTPUT"},
		{filter4Cmd, "-N U30STA_INPUT"},
		{filter6Cmd, "-A INPUT -j U30STA6_INPUT"},
		{filter4Cmd, "-N U30STA_FORWARD"},
		{filter4Cmd, "-N U30STA_DNS_BLK"},
		{natCmd, "-N U30STA_DNS_OUT"},
		{natCmd, "-N U30STA_NAT"},
		{natCmd, "-N U30STA_DNAT"},
	} {
		e.host = snapshotHost{h, c.command, c.line + "\n", false}
		if _, err := e.Check(context.Background(), mod); ErrorCode(err) != "network_collision" {
			t.Errorf("expected collision on %q, got %v", c.line, err)
		}
	}
	for _, c := range []struct{ command, line string }{
		{rulesCmd, "10: from all lookup local"},
		{filter6Cmd, "-P INPUT ACCEPT\n-P FORWARD ACCEPT"},
		{natCmd, "-P PREROUTING ACCEPT\n-P OUTPUT ACCEPT"},
	} {
		e.host = snapshotHost{h, c.command, c.line + "\n", true}
		if _, err := e.Check(context.Background(), mod); ErrorCode(err) != "network_unavailable" {
			t.Errorf("accepted incomplete snapshot %q: %v", c.line, err)
		}
	}
	e.host = snapshotHost{h, rulesCmd, "95010: from all lookup 201320\n", false}
	if _, err := e.Check(context.Background(), mod); err != nil {
		t.Fatal("unrelated priority or table rejected", err)
	}
}

func TestUninstallDefersBeforeStoppingControllerWhileStaActive(t *testing.T) {
	ctx := context.Background()
	e, h, fs, mod := fixtureEngine(t)
	preparedFixture(t, e, fs, mod)
	if _, err := e.Boot(ctx, mod); err != nil {
		t.Fatal(err)
	}
	before := len(h.calls)
	for _, c := range []struct{ command, line string }{
		{rulesCmd, "9501: from all lookup 20132"},
		{routesCmd, "unreachable default table 20132 metric 32760"},
		{filter6Cmd, "-A INPUT -j U30STA6_INPUT"},
		{natCmd, "-N U30STA_DNAT"},
	} {
		e.host = snapshotHost{h, c.command, c.line + "\n", false}
		r, err := e.Uninstall(ctx, mod)
		if ErrorCode(err) != "wifi_sta_active" || !r.Deferred || r.Complete || !h.installed {
			t.Fatalf("expected safe deferral for %q, got %+v %v", c.line, r, err)
		}
	}
	for _, call := range h.calls[before:] {
		if strings.Contains(call, "webbridge stop") || strings.Contains(call, "control.sh stop") || strings.Contains(call, "pm uninstall") {
			t.Fatal("tore down management before STA exit", call)
		}
	}
	if _, err := os.Stat(fs.Local(Base + "/web/state.json")); err != nil {
		t.Fatal("state lost before STA exit")
	}
	e.host = h
	if r, err := e.Uninstall(ctx, mod); err != nil || !r.Complete {
		t.Fatal("could not retry after STA exit", err)
	}
}
