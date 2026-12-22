package com.codex.u30vpn;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

final class Model {
    static final class Node {
        final String id;
        final String name;
        final int delay;
        final Boolean alive;
        Node(JSONObject json) {
            id = json.optString("id", "");
            name = text(json.optString("name", "节点"), 160);
            delay = json.isNull("delay") ? -1 : json.optInt("delay", -1);
            alive = json.isNull("alive") ? null : json.optBoolean("alive");
        }
        String latency() {
            if (Boolean.FALSE.equals(alive)) return "上次测速未通过";
            return delay > 0 ? delay + " ms" : "未测速";
        }
    }

    static final class Device {
        final Integer batteryPct;
        final String batteryStatus;
        final Double batteryTempC;
        final Double socTempC;
        final Integer batteryCurrentMa;
        final Boolean directPowerProtect;
        final Boolean usbOnline;
        final Boolean wifiApEnabled;
        final boolean wifiControlConfigured;
        final String uplinkActive;
        final Boolean wifiStaEnabled;
        final Boolean wifiStaConnected;
        final String wifiStaSsid;
        final String wifiStaIp;
        final Boolean wifiStaFirewall;

        Device(JSONObject json) {
            batteryPct = json.isNull("batteryPct") ? null : json.optInt("batteryPct");
            batteryStatus = text(json.optString("batteryStatus", ""), 32);
            batteryTempC = json.isNull("batteryTempC") ? null : json.optDouble("batteryTempC");
            socTempC = json.isNull("socTempC") ? null : json.optDouble("socTempC");
            batteryCurrentMa = json.isNull("batteryCurrentMa") ? null : json.optInt("batteryCurrentMa");
            directPowerProtect = json.isNull("directPowerProtect") ? null : json.optBoolean("directPowerProtect");
            usbOnline = json.isNull("usbOnline") ? null : json.optBoolean("usbOnline");
            wifiControlConfigured = json.optBoolean("wifiControlConfigured", false);
            wifiApEnabled = json.isNull("wifiApEnabled") ? null : json.optBoolean("wifiApEnabled");
            uplinkActive = text(json.optString("uplinkActive", ""), 24);
            wifiStaEnabled = json.isNull("wifiStaEnabled") ? null : json.optBoolean("wifiStaEnabled");
            wifiStaConnected = json.isNull("wifiStaConnected") ? null : json.optBoolean("wifiStaConnected");
            wifiStaSsid = text(json.optString("wifiStaSsid", ""), 64);
            wifiStaIp = text(json.optString("wifiStaIp", ""), 32);
            wifiStaFirewall = json.isNull("wifiStaFirewall") ? null : json.optBoolean("wifiStaFirewall");
        }

        boolean isStaMode() {
            return Boolean.TRUE.equals(wifiStaEnabled);
        }

        boolean tempWarn() {
            return batteryTempC != null && !Double.isNaN(batteryTempC) && batteryTempC >= 42.0;
        }

        boolean tempDanger() {
            return batteryTempC != null && !Double.isNaN(batteryTempC) && batteryTempC >= 45.0;
        }

        String compactSummary() {
            StringBuilder sb = new StringBuilder();
            if (isStaMode()) {
                sb.append("cellular".equals(uplinkActive) ? "蜂窝上行" : "wifi_sta".equals(uplinkActive) ? "外接Wi-Fi" : "外接待连");
                if (batteryPct != null) sb.append(" · 电").append(batteryPct).append("%");
                if (batteryTempC != null && !Double.isNaN(batteryTempC)) {
                    sb.append(' ').append(String.format(Locale.US, "%.1f°C", batteryTempC));
                }
                return sb.toString();
            }
            if (batteryPct != null) sb.append("电").append(batteryPct).append("%");
            if (batteryTempC != null && !Double.isNaN(batteryTempC)) {
                if (sb.length() > 0) sb.append(' ');
                sb.append(String.format(Locale.US, "%.1f°C", batteryTempC));
            }
            if (usbOnline != null) {
                if (sb.length() > 0) sb.append(" · ");
                sb.append(usbOnline ? "USB" : "电池");
            }
            if (wifiApEnabled != null) {
                if (sb.length() > 0) sb.append(" · ");
                sb.append(wifiApEnabled ? "AP开" : "AP关");
            }
            return sb.length() > 0 ? sb.toString() : "硬件遥测待读取";
        }

        String batteryLine() {
            if (isStaMode()) {
                if (Boolean.TRUE.equals(wifiStaConnected) && !wifiStaSsid.isEmpty()) {
                    return "外接: " + wifiStaSsid;
                }
                return "外接 Wi-Fi · 请网页配网";
            }
            StringBuilder sb = new StringBuilder();
            sb.append(batteryPct != null ? "电 " + batteryPct + "%" : "电 --");
            if (batteryTempC != null && !Double.isNaN(batteryTempC)) {
                sb.append(" · ").append(String.format(Locale.US, "%.1f°C", batteryTempC));
            }
            if (Boolean.TRUE.equals(directPowerProtect)) {
                sb.append(" · 护充");
            }
            return sb.toString();
        }

        String linkLine() {
            if (isStaMode()) {
                StringBuilder sb = new StringBuilder();
                if (batteryPct != null) sb.append("电").append(batteryPct).append("%");
                if (batteryTempC != null && !Double.isNaN(batteryTempC)) {
                    if (sb.length() > 0) sb.append(' ');
                    sb.append(String.format(Locale.US, "%.1f°C", batteryTempC));
                }
                if (Boolean.TRUE.equals(wifiStaFirewall)) {
                    if (sb.length() > 0) sb.append(" · ");
                    sb.append("入站已隔离");
                }
                return sb.length() > 0 ? sb.toString() : "外接 Wi-Fi 模式";
            }
            StringBuilder sb = new StringBuilder();
            if (socTempC != null && !Double.isNaN(socTempC)) {
                sb.append("SoC ").append(String.format(Locale.US, "%.1f°C", socTempC));
            } else {
                sb.append("SoC --");
            }
            if (usbOnline != null) {
                sb.append(" · ").append(usbOnline ? "USB · 5G" : "仅电池");
            }
            return sb.toString();
        }
    }

    final String version;
    final boolean enabled;
    final boolean running;
    final String state;
    final String routingMode;
    final String activeMode;
    final String globalTarget;
    final String degradedReason;
    final String healthCheckedAt;
    final String selectedId;
    final String activeId;
    final String publicKey;
    final String message;
    final long serverTime;
    final long receivedAt;
    final List<Node> nodes;
    final boolean subscriptionConfigured;
    final String updatedAt;
    final String subscriptionHost;
    final int subscriptionNodeCount;
    final String jobKind;
    final String jobNodeId;
    final String jobStatus;
    final String jobMessage;
    final Device device;

    Model(JSONObject json) throws JSONException {
        if (!json.optBoolean("ok") || !json.optBoolean("installed")) throw new JSONException("not installed");
        version = text(json.optString("version", ""), 32);
        enabled = json.optBoolean("desiredEnabled");
        running = json.optBoolean("running");
        state = json.optString("state", "error");
        routingMode = "global".equals(json.optString("routingMode", "rule")) ? "global" : "rule";
        activeMode = json.optString("activeMode", "");
        globalTarget = text(json.optString("globalTarget", ""), 64);
        degradedReason = text(json.optString("degradedReason", ""), 64);
        healthCheckedAt = text(json.optString("healthCheckedAt", ""), 64);
        selectedId = json.optString("selectedId", "Auto");
        activeId = json.optString("activeId", "");
        publicKey = json.optString("publicKeyPem", "");
        message = text(json.optString("message", ""), 300);
        serverTime = json.optLong("serverTime", 0);
        receivedAt = android.os.SystemClock.elapsedRealtime();
        JSONArray source = json.optJSONArray("nodes");
        nodes = new ArrayList<>();
        if (source != null) {
            if (source.length() > 4096) throw new JSONException("too many nodes");
            for (int i = 0; i < source.length(); i++) {
                Node node = new Node(source.getJSONObject(i));
                if (!node.id.matches("n-[a-f0-9]{16,64}")) throw new JSONException("invalid node");
                nodes.add(node);
            }
        }
        JSONObject subscription = json.optJSONObject("subscription");
        subscriptionConfigured = subscription != null && subscription.optBoolean("configured");
        updatedAt = subscription == null ? "" : text(subscription.optString("updatedAt", ""), 64);
        subscriptionHost = subscription == null ? "" : text(subscription.optString("host", ""), 128);
        subscriptionNodeCount = subscription == null ? nodes.size() : subscription.optInt("nodeCount", nodes.size());
        JSONObject job = json.optJSONObject("job");
        jobKind = job == null ? "" : job.optString("kind", "");
        String target = job == null ? "" : job.optString("nodeId", "");
        jobNodeId = target.matches("n-[a-f0-9]{16,64}") ? target : "";
        jobStatus = job == null ? "" : job.optString("status", "");
        jobMessage = job == null ? "" : text(job.optString("message", ""), 300);
        JSONObject dev = json.optJSONObject("device");
        device = dev == null ? null : new Device(dev);
    }

    boolean busy() { return "busy".equals(state) || "running".equals(jobStatus); }

    boolean isGlobalMode() { return "global".equals(routingMode); }

    boolean isDegraded() { return "degraded".equals(state); }

    boolean isFailedBlocked() { return "failed_blocked".equals(state); }

    boolean isCheckRequired() { return "check_required".equals(state); }

    boolean probing() { return "probe-nodes".equals(jobKind) && "running".equals(jobStatus); }

    boolean probingNode(String id) {
        return "probe-node".equals(jobKind) && "running".equals(jobStatus) && jobNodeId.equals(id);
    }

    boolean switchingMode() { return "set-mode".equals(jobKind) && "running".equals(jobStatus); }

    boolean togglingWifi() { return "set-wifi-ap".equals(jobKind) && "running".equals(jobStatus); }

    boolean checkingHealth() { return "check-health".equals(jobKind) && "running".equals(jobStatus); }

    boolean switchingUplink() {
        return ("set-uplink".equals(jobKind) || "wifi-connect".equals(jobKind) || "wifi-scan".equals(jobKind))
                && "running".equals(jobStatus);
    }

    long requestTime() {
        if (serverTime <= 0) return System.currentTimeMillis();
        return serverTime + Math.max(0, android.os.SystemClock.elapsedRealtime() - receivedAt);
    }

    String name(String id) {
        if ("Auto".equals(id)) return "自动选择";
        for (Node node : nodes) if (node.id.equals(id)) return node.name;
        return "尚未确定";
    }

    String modeShortLabel() {
        return isGlobalMode() ? "全局代理" : "规则分流";
    }

    String degradedText() {
        switch (degradedReason) {
            case "global_direct_risk": return "全局出口异常，请重切";
            case "mode_mismatch": return "模式未同步，请重切";
            case "exit_unreachable": return "出口不可达，请检测或换节点";
            case "node_unhealthy": return "当前节点异常，请换节点";
            default: return "出口状态异常，请检测";
        }
    }

    String actualState() {
        if (busy()) {
            if (switchingMode()) return "正在切换模式…";
            if (togglingWifi()) return "正在切换热点…";
            if (switchingUplink()) return "正在切换上行…";
            if (checkingHealth()) return "正在检测出口…";
            return "正在处理…";
        }
        if (isFailedBlocked()) return "核心中断 · 已阻断";
        if (isCheckRequired()) return "待检查 · 阻断未确认";
        if (isDegraded()) return "出口异常 · " + (isGlobalMode() ? "全局" : "规则");
        if ("error".equals(state)) return "状态异常，请检查";
        if ("running".equals(state) && running) return enabled ? "运行中 · " + modeShortLabel() : "VPN 正在关闭…";
        if ("starting".equals(state)) return "VPN 正在启动…";
        if (enabled) return "VPN 未运行，请刷新";
        return "已关闭 · 原厂联网";
    }

    static String text(String raw, int maximum) {
        if (raw == null) return "";
        String safe = raw.replaceAll("[\\p{Cc}&&[^\\n\\t]]", "").replace('\n', ' ').replace('\t', ' ');
        return safe.length() <= maximum ? safe : safe.substring(0, maximum) + "…";
    }

    static String error(JSONObject json) {
        JSONObject error = json.optJSONObject("error");
        String code = error == null ? "" : error.optString("code", "");
        switch (code) {
            case "busy": return "正在处理上一项操作";
            case "invalid_request":
            case "replayed_request": return "请求已过期，请刷新重试";
            case "invalid_node": return "该节点已不存在，请刷新";
            case "download_failed": return "下载失败，已保留原配置";
            case "invalid_subscription": return "订阅无效，已保留原配置";
            case "apply_failed": return "应用失败，已恢复原配置";
            case "control_failed": return "开关未完成，请刷新状态";
            case "vpn_stopped": return "请先开启 VPN 再测速";
            case "probe_failed": return "测速未完成，请重试";
            case "probe_interrupted": return "上次测速被中断，请重试";
            case "mode_switch_failed": return "模式切换未完成，请重试";
            case "usb_required_for_wifi_off": return "未连 USB，已阻止关热点";
            case "wifi_password_required": return "请先在网页设原厂密码";
            case "wifi_sta_unsupported": return "外接组件不可用";
            case "wifi_network_conflict": return "网络规则已占用";
            case "wifi_eap_unsupported": return "企业认证暂不支持";
            case "wifi_control_failed": return "热点切换未完成，请刷新";
            case "usb_required_for_wifi_sta": return "未连 USB，已阻止切外接";
            case "wifi_sta_disabled": return "请先进入外接 Wi-Fi 模式";
            case "wifi_sta_failed": return "外接 Wi-Fi 切换失败";
            case "wifi_scan_failed": return "扫描 Wi-Fi 失败，请重试";
            case "wifi_connect_failed": return "连接外部 Wi-Fi 失败";
            case "wifi_subnet_conflict": return "上游网段冲突，已自动断开";
            case "wifi_forget_failed": return "移除 Wi-Fi 失败，请刷新";
            case "unauthorized":
            case "untrusted_client": return "本机授权未通过，请重新安装";
            case "not_initialized": return "管理组件尚未初始化";
            case "not_configured": return "请先添加有效订阅，再开启 VPN";
            default: return "操作未完成，请刷新后重试";
        }
    }
}
