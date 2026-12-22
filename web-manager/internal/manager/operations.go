package manager

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"u30pro/webmanager/internal/subscription"
)

func (m *Manager) Init() error {
	if err := m.storageReady(); err != nil {
		return err
	}
	unlock, err := acquireLock(m.webPath("manager.lock"), false)
	if err != nil {
		return err
	}
	defer unlock()
	if err = m.createKey(); err != nil {
		return err
	}
	if _, err = os.Lstat(m.webPath("state.json")); err == nil {
		s, readErr := m.readState()
		if readErr != nil {
			return readErr
		}
		if s.SubscriptionURL == "" {
			initialURL, e := m.initialSubscription()
			if e != nil {
				return e
			}
			if initialURL != "" {
				s.SubscriptionURL = initialURL
				return m.writeState(s)
			}
		}
		return nil
	} else if !os.IsNotExist(err) {
		return fail("storage_failed")
	}
	b, err := readBounded(m.webPath("initial-nodes.json"), 4<<20)
	if err != nil {
		return fail("not_initialized")
	}
	var nodes []subscription.Node
	if json.Unmarshal(b, &nodes) != nil || len(nodes) == 0 || len(nodes) > 4096 {
		return fail("not_initialized")
	}
	seen := map[string]bool{}
	for _, n := range nodes {
		if !stableID.MatchString(n.ID) || seen[n.ID] || n.Name == "" {
			return fail("not_initialized")
		}
		seen[n.ID] = true
	}
	provider, err := readBounded(m.providerPath(), 8<<20)
	if err != nil || len(provider) == 0 {
		return fail("not_initialized")
	}
	initialURL, err := m.initialSubscription()
	if err != nil {
		return err
	}
	return m.writeState(State{Schema: 1, DesiredEnabled: true, RoutingMode: ModeRule, SelectedID: "Auto", Nodes: nodes, SubscriptionURL: initialURL})
}
func (m *Manager) initialSubscription() (string, error) {
	path := m.webPath("initial-subscription.txt")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil || !info.Mode().IsRegular() || (!m.Test && (info.Mode().Perm() != 0600 || !ownedRoot(info))) {
		return "", fail("insecure_storage")
	}
	b, err := readBounded(path, 8193)
	if err != nil {
		return "", fail("storage_failed")
	}
	raw := strings.TrimSpace(string(b))
	if _, err = subscriptionURL(raw); err != nil {
		return "", fail("invalid_request")
	}
	return raw, nil
}
func (m *Manager) Status() (Status, error) {
	out := Status{OK: true, Version: Version, Installed: true, Nodes: []PublicNode{}, ServerTime: m.Now().UnixMilli()}
	if err := m.storageReady(); err != nil {
		return out, err
	}
	unlock, lockErr := acquireLock(m.webPath("manager.lock"), false)
	busy := lockErr != nil && ErrorCode(lockErr) == "busy"
	if lockErr != nil && !busy {
		return out, lockErr
	}
	if !busy {
		defer unlock()
		if err := m.recoverTransaction(); err != nil {
			return out, err
		}
		m.reapJob()
	}
	s, err := m.readState()
	if err != nil {
		return out, err
	}
	out.DesiredEnabled = s.DesiredEnabled
	out.RoutingMode = normalizeMode(s.RoutingMode)
	out.SelectedID = s.SelectedID
	out.Message = s.Message
	out.HealthCheckedAt = s.HealthCheckedAt
	out.PublicKeyPEM, err = m.publicKey()
	if err != nil {
		return out, err
	}
	host := ""
	if u, e := url.Parse(s.SubscriptionURL); e == nil {
		host = u.Hostname()
	}
	out.Subscription = PublicSubscription{s.SubscriptionURL != "", s.UpdatedAt, host, len(s.Nodes)}
	snap := NativeSnapshot{}
	if m.Core != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		var snapshotErr error
		snap, snapshotErr = m.Core.Snapshot(ctx)
		if snapshotErr != nil {
			snap = NativeSnapshot{}
		}
		cancel()
	}
	out.Running = snap.Running
	out.ActiveID = snap.Active
	out.ActiveMode = snap.Mode
	out.GlobalTarget = snap.GlobalNow
	for _, n := range s.Nodes {
		p := PublicNode{ID: n.ID, Name: n.Name, Type: n.Type}
		if v, ok := snap.Nodes[n.ID]; ok {
			p.Delay = v.Delay
			p.Alive = v.Alive
		}
		out.Nodes = append(out.Nodes, p)
	}
	if m.DeviceProbe != nil {
		devCtx, devCancel := context.WithTimeout(context.Background(), 4*time.Second)
		out.Device = m.DeviceProbe(devCtx)
		devCancel()
		if out.Device != nil && out.Device.WifiStaEnabled != nil && *out.Device.WifiStaEnabled {
			out.Device.WifiScan = m.readWifiScan()
		}
	}
	if out.Device == nil {
		out.Device = &DeviceHealth{}
	}
	_, authErr := m.deviceAuth()
	out.Device.WifiControlConfigured = authErr == nil
	svcRaw, _ := readBounded(filepath.Join(m.Base, "state"), 128)
	svc := strings.TrimSpace(string(svcRaw))
	if busy {
		out.State = "busy"
	} else if svc == "FAILED_BLOCKED" {
		out.State = "failed_blocked"
	} else if svc == "CHECK_REQUIRED" {
		out.State = "check_required"
	} else if snap.Running && svc == "RUNNING" && s.DesiredEnabled {
		degradedReason := evaluateDegraded(s, snap)
		if degradedReason != "" {
			out.State = "degraded"
			out.DegradedReason = degradedReason
		} else {
			out.State = "running"
		}
	} else if !snap.Running && !s.DesiredEnabled {
		out.State = "stopped"
	} else if svc == "STARTING" || svc == "WAITING_LAN_BLOCKED" {
		out.State = "starting"
	} else {
		out.State = "error"
	}
	if j, e := m.readJob(); e == nil {
		public := j.Job
		out.Job = &public
	}
	return out, nil
}

// evaluateDegraded performs purely passive checks (zero background network traffic)
// to prevent misleading green RUNNING state when GLOBAL leaks DIRECT, mode drifts,
// the active node is known dead, or the last on-demand health check failed.
func evaluateDegraded(s State, snap NativeSnapshot) string {
	if snap.Mode == ModeGlobal && snap.GlobalNow != "" && snap.GlobalNow != "VPN" {
		return "global_direct_risk"
	}
	if snap.Mode != "" && snap.Mode != normalizeMode(s.RoutingMode) {
		return "mode_mismatch"
	}
	if s.HealthOK != nil && !*s.HealthOK {
		if s.DegradedReason != "" {
			return s.DegradedReason
		}
		return "exit_unreachable"
	}
	if activeNode, ok := snap.Nodes[snap.Active]; ok && activeNode.Alive != nil && !*activeNode.Alive {
		return "node_unhealthy"
	}
	return ""
}

func (m *Manager) Boot() error {
	if err := m.storageReady(); err != nil {
		return err
	}
	unlock, err := acquireLock(m.webPath("manager.lock"), true)
	if err != nil {
		return err
	}
	defer unlock()
	if err = m.recoverTransaction(); err != nil {
		return err
	}
	m.reapJob()
	s, err := m.readState()
	if err != nil {
		return err
	}
	if !s.DesiredEnabled {
		return nil
	}
	if err := m.syncModeFile(s.RoutingMode); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Second)
	defer cancel()
	if err = m.Control(ctx, "start"); err != nil {
		return err
	}
	return m.waitAndSelect(ctx, s.SelectedID, normalizeMode(s.RoutingMode))
}
func (m *Manager) waitAndSelect(ctx context.Context, id, mode string) error {
	for attempt := 0; attempt < 30; attempt++ {
		svcReady := m.Test
		if !svcReady {
			if raw, err := readBounded(filepath.Join(m.Base, "state"), 128); err == nil && strings.TrimSpace(string(raw)) == "RUNNING" {
				svcReady = true
			}
		}
		if svcReady {
			if snapshot, err := m.Core.Snapshot(ctx); err == nil && snapshot.Running {
				if snapshot.Mode != "" && (snapshot.Mode != mode || (mode == ModeGlobal && snapshot.GlobalNow != "VPN")) {
					if _, err = m.Core.SwitchMode(ctx, m.configPath(mode), mode, id, false); err == nil {
						return nil
					}
				} else if err = m.Core.Select(ctx, id); err == nil {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return fail("control_failed")
		case <-time.After(time.Second):
		}
	}
	return fail("control_failed")
}
func (m *Manager) perform(ctx context.Context, r Request) error {
	_, err := m.performWithMessage(ctx, r)
	return err
}
func (m *Manager) performWithMessage(ctx context.Context, r Request) (string, error) {
	s, err := m.readState()
	if err != nil {
		return "", err
	}
	switch r.Action {
	case "set-enabled":
		enabled := *r.Enabled
		if enabled && len(s.Nodes) == 0 {
			return "", fail("not_configured")
		}
		if enabled {
			if err := m.syncModeFile(s.RoutingMode); err != nil {
				return "", err
			}
		}
		s.DesiredEnabled = enabled
		s.Message = ""
		s.HealthOK = nil
		s.HealthCheckedAt = ""
		s.DegradedReason = ""
		if err = m.writeState(s); err != nil {
			return "", err
		}
		action := "stop"
		if enabled {
			action = "start"
		}
		if err = m.Control(ctx, action); err != nil {
			return "", err
		}
		if enabled {
			return "", m.waitAndSelect(ctx, s.SelectedID, normalizeMode(s.RoutingMode))
		}
		return "", nil
	case "select":
		found := r.ID == "Auto"
		for _, n := range s.Nodes {
			found = found || n.ID == r.ID
		}
		if !found {
			return "", fail("invalid_node")
		}
		previous := s.SelectedID
		if s.DesiredEnabled {
			if err = m.Core.Select(ctx, r.ID); err != nil {
				return "", fail("apply_failed")
			}
		}
		s.SelectedID = r.ID
		if normalizeMode(s.RoutingMode) == ModeGlobal {
			s.GlobalSelectedID = r.ID
		} else {
			s.RuleSelectedID = r.ID
		}
		s.Message = ""
		s.HealthOK = nil
		s.HealthCheckedAt = ""
		s.DegradedReason = ""
		if err = m.writeState(s); err != nil {
			if s.DesiredEnabled {
				m.Core.Select(ctx, previous)
			}
			return "", err
		}
		return "", nil
	case "set-mode":
		targetMode := normalizeMode(r.Mode)
		previousMode := normalizeMode(s.RoutingMode)
		previousSelected := s.SelectedID
		// Preserve the outgoing mode's node choice so switching back restores it.
		if previousMode == ModeGlobal && s.GlobalSelectedID == "" {
			s.GlobalSelectedID = previousSelected
		} else if previousMode == ModeRule && s.RuleSelectedID == "" {
			s.RuleSelectedID = previousSelected
		}
		targetSelected := resolveNodeForMode(s, targetMode)
		closeDirect := targetMode == ModeGlobal
		if r.CloseDirect != nil {
			closeDirect = *r.CloseDirect
		}
		if s.DesiredEnabled && m.Core != nil {
			snap, snapErr := m.Core.Snapshot(ctx)
			if snapErr != nil || !snap.Running {
				return "", fail("mode_switch_failed")
			}
			// Persist the mode only after live reload and selector checks succeed.
			if _, err = m.Core.SwitchMode(ctx, m.configPath(targetMode), targetMode, targetSelected, closeDirect); err != nil {
				// Use an independent rollback timeout so an expired caller ctx never prevents live recovery.
				rbCtx, rbCancel := context.WithTimeout(context.Background(), 5*time.Second)
				_, rbErr := m.Core.SwitchMode(rbCtx, m.configPath(previousMode), previousMode, previousSelected, previousMode == ModeGlobal)
				rbCancel()
				if rbErr != nil {
					bad := false
					s.HealthOK = &bad
					s.DegradedReason = "mode_mismatch"
					_ = m.writeState(s)
				}
				return "", fail("mode_switch_failed")
			}
		}
		if err = m.syncModeFile(targetMode); err != nil {
			if s.DesiredEnabled && m.Core != nil {
				rbCtx, rbCancel := context.WithTimeout(context.Background(), 5*time.Second)
				_, _ = m.Core.SwitchMode(rbCtx, m.configPath(previousMode), previousMode, previousSelected, previousMode == ModeGlobal)
				rbCancel()
			}
			return "", err
		}
		s.RoutingMode = targetMode
		s.SelectedID = targetSelected
		if targetMode == ModeGlobal {
			s.GlobalSelectedID = targetSelected
		} else {
			s.RuleSelectedID = targetSelected
		}
		s.Message = ""
		if targetSelected != previousSelected || targetMode != previousMode {
			s.HealthOK = nil
			s.HealthCheckedAt = ""
		}
		if s.DegradedReason == "mode_mismatch" || s.DegradedReason == "global_direct_risk" {
			s.DegradedReason = ""
		}
		if err = m.writeState(s); err != nil {
			_ = m.syncModeFile(previousMode)
			if s.DesiredEnabled && m.Core != nil {
				rbCtx, rbCancel := context.WithTimeout(context.Background(), 5*time.Second)
				_, _ = m.Core.SwitchMode(rbCtx, m.configPath(previousMode), previousMode, previousSelected, previousMode == ModeGlobal)
				rbCancel()
			}
			return "", err
		}
		nodeName := findNodeName(s.Nodes, targetSelected)
		if targetMode == ModeGlobal {
			if targetSelected != previousSelected && nodeName != "" {
				return "已切换至全局代理（恢复上次节点 " + nodeName + "）", nil
			}
			return "已切换至全局代理", nil
		}
		if targetSelected != previousSelected && nodeName != "" {
			return "已切换至规则分流模式（恢复上次节点 " + nodeName + "）", nil
		}
		return "已切换至规则分流模式", nil
	case "set-wifi-ap":
		if m.WifiToggle == nil {
			return "", fail("wifi_control_failed")
		}
		if err = m.WifiToggle(ctx, *r.Enabled); err != nil {
			return "", err
		}
		if *r.Enabled {
			if s.DesiredEnabled && m.Core != nil {
				_ = m.Core.ResetConnectionsAndDNS(ctx)
			}
			return "Wi-Fi 热点已开启", nil
		}
		return "Wi-Fi 热点已关闭（USB 有线继续工作）", nil
	case "set-uplink":
		if m.UplinkSwitch == nil {
			return "", fail("wifi_sta_failed")
		}
		restoreAp := r.Uplink == UplinkCellular
		if r.RestoreAP != nil {
			restoreAp = *r.RestoreAP
		}
		msg, err := m.UplinkSwitch(ctx, r.Uplink, restoreAp)
		if err != nil {
			return "", err
		}
		if s.DesiredEnabled && m.Core != nil {
			_ = m.Core.ResetConnectionsAndDNS(ctx)
		}
		s.HealthOK = nil
		s.HealthCheckedAt = ""
		s.DegradedReason = ""
		_ = m.writeState(s)
		return msg, nil
	case "wifi-scan":
		if m.WifiScan == nil {
			return "", fail("wifi_scan_failed")
		}
		items, err := m.WifiScan(ctx)
		if err != nil {
			return "", err
		}
		if err = m.saveWifiScan(items); err != nil {
			return "", err
		}
		return "已扫描到 " + strconv.Itoa(len(items)) + " 个 Wi-Fi 网络", nil
	case "wifi-connect":
		if r.Security == "eap" {
			return "", fail("wifi_eap_unsupported")
		}
		if m.WifiConnect == nil {
			return "", fail("wifi_connect_failed")
		}
		msg, err := m.WifiConnect(ctx, r.SSID, r.Security, r.Identity, r.Password, r.EapMethod)
		if err != nil {
			return "", err
		}
		if s.DesiredEnabled && m.Core != nil {
			_ = m.Core.ResetConnectionsAndDNS(ctx)
		}
		s.HealthOK = nil
		s.HealthCheckedAt = ""
		s.DegradedReason = ""
		_ = m.writeState(s)
		return msg, nil
	case "wifi-forget":
		if m.WifiForget == nil || r.NetworkID == nil {
			return "", fail("wifi_forget_failed")
		}
		if err = m.WifiForget(ctx, *r.NetworkID); err != nil {
			return "", err
		}
		return "已移除保存的 Wi-Fi 网络", nil
	case "check-health":
		if !s.DesiredEnabled || m.Core == nil {
			return "", fail("vpn_stopped")
		}
		snap, snapErr := m.Core.Snapshot(ctx)
		if snapErr != nil || !snap.Running {
			return "", fail("vpn_stopped")
		}
		nowStr := m.Now().UTC().Format(time.RFC3339)
		healthErr := m.Core.Health(ctx)
		ok := healthErr == nil
		s.HealthOK = &ok
		s.HealthCheckedAt = nowStr
		if ok {
			s.DegradedReason = ""
			s.Message = ""
		} else {
			s.DegradedReason = "exit_unreachable"
		}
		if err = m.writeState(s); err != nil {
			return "", err
		}
		if ok {
			return "出口连通正常（204）", nil
		}
		return "出口不可达，已标记为降级状态", nil
	case "update-subscription":
		return "", m.update(ctx, r.URL, s)
	case "probe-node":
		if r.Enabled != nil || r.URL != "" || !stableID.MatchString(r.ID) {
			return "", fail("invalid_request")
		}
		found := false
		for _, node := range s.Nodes {
			found = found || node.ID == r.ID
		}
		if !found {
			return "", fail("invalid_node")
		}
		if !s.DesiredEnabled || m.Core == nil {
			return "", fail("vpn_stopped")
		}
		probeCtx, cancel := context.WithTimeout(ctx, singleProbeTotalTimeout)
		defer cancel()
		snapshot, err := m.Core.Snapshot(probeCtx)
		if err != nil || !snapshot.Running {
			return "", fail("vpn_stopped")
		}
		if _, exists := snapshot.Nodes[r.ID]; !exists {
			return "", fail("invalid_node")
		}
		if err = m.Core.ProbeNode(probeCtx, r.ID); err != nil {
			if ErrorCode(err) == "invalid_node" {
				return "", err
			}
			return "", fail("probe_failed")
		}
		return "", nil
	case "probe-nodes":
		if r.Enabled != nil || r.ID != "" || r.URL != "" {
			return "", fail("invalid_request")
		}
		if !s.DesiredEnabled || m.Core == nil {
			return "", fail("vpn_stopped")
		}
		probeCtx, cancel := context.WithTimeout(ctx, manualProbeTotalTimeout)
		defer cancel()
		snapshot, err := m.Core.Snapshot(probeCtx)
		if err != nil || !snapshot.Running {
			return "", fail("vpn_stopped")
		}
		if m.Core.Probe(probeCtx) != nil {
			return "", fail("probe_failed")
		}
		return "", nil
	}
	return "", fail("invalid_request")
}
func (m *Manager) update(ctx context.Context, newURL string, s State) error {
	target := newURL
	if target == "" {
		target = s.SubscriptionURL
	}
	if _, err := subscriptionURL(target); err != nil {
		return fail("download_failed")
	}
	var raw []byte
	var err error
	if s.DesiredEnabled && m.FetchProxy != nil {
		raw, err = m.FetchProxy(ctx, target, "http://127.0.0.1:17890")
		if err != nil && normalizeMode(s.RoutingMode) != ModeGlobal && m.Fetch != nil {
			raw, err = m.Fetch(ctx, target)
		}
	} else {
		raw, err = m.Fetch(ctx, target)
	}
	if err != nil {
		return fail("download_failed")
	}
	normalized, err := subscription.Normalize(raw)
	if err != nil {
		return fail("invalid_subscription")
	}
	validationCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	err = m.Validate(validationCtx, normalized.Proxies)
	cancel()
	if err != nil {
		return fail("invalid_subscription")
	}
	next := s
	next.SubscriptionURL = target
	next.Nodes = normalized.Nodes
	next.UpdatedAt = m.Now().UTC().Format(time.RFC3339)
	next.Message = ""
	next.HealthOK = nil
	next.HealthCheckedAt = ""
	next.DegradedReason = ""
	found := s.SelectedID == "Auto"
	for _, n := range next.Nodes {
		found = found || n.ID == s.SelectedID
	}
	if !found {
		next.SelectedID = "Auto"
		next.Message = "原来选择的节点已移除，已恢复自动选择"
	}
	if next.RuleSelectedID != "" && !nodeExists(next.Nodes, next.RuleSelectedID) {
		next.RuleSelectedID = ""
	}
	if next.GlobalSelectedID != "" && !nodeExists(next.Nodes, next.GlobalSelectedID) {
		next.GlobalSelectedID = ""
	}
	if err = m.beginTransaction(normalized.Provider, next); err != nil {
		return err
	}
	rollback := func() error {
		if m.recoverTransaction() != nil {
			return fail("rollback_failed")
		}
		return fail("apply_failed")
	}
	if err = atomicWrite(m.providerPath(), normalized.Provider, 0600); err != nil {
		return rollback()
	}
	if s.DesiredEnabled {
		snapshot, e := m.Core.Snapshot(ctx)
		if e != nil || !snapshot.Running {
			return rollback()
		}
		if m.Core.Refresh(ctx) != nil {
			return rollback()
		}
		snapshot, e = m.Core.Snapshot(ctx)
		if e != nil || len(snapshot.Nodes) != len(next.Nodes) {
			return rollback()
		}
		for _, n := range next.Nodes {
			if _, exists := snapshot.Nodes[n.ID]; !exists {
				return rollback()
			}
		}
		if m.Core.Select(ctx, next.SelectedID) != nil || m.Core.Health(ctx) != nil {
			return rollback()
		}
	}
	if err = m.writeState(next); err != nil {
		return rollback()
	}
	if err = m.commitTransaction(); err != nil {
		return rollback()
	}
	return m.cleanupTransaction()
}

func nodeExists(nodes []subscription.Node, id string) bool {
	if id == "Auto" {
		return true
	}
	for _, n := range nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

func findNodeName(nodes []subscription.Node, id string) string {
	for _, n := range nodes {
		if n.ID == id {
			return n.Name
		}
	}
	return ""
}

// Each mode uses the user's last explicit choice. A new mode keeps the
// current selection, independent of provider labels and transport names.
func resolveNodeForMode(s State, targetMode string) string {
	id := s.RuleSelectedID
	if targetMode == ModeGlobal {
		id = s.GlobalSelectedID
	}
	if id != "" && nodeExists(s.Nodes, id) {
		return id
	}
	if nodeExists(s.Nodes, s.SelectedID) {
		return s.SelectedID
	}
	return "Auto"
}
