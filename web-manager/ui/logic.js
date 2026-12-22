function createVPNLogic(forge, randomBytes) {
  'use strict';
  const LABEL = 'u30pro-vpn-web-v1';
  const STATES = Object.freeze({
    running: '运行中',
    degraded: '出口异常',
    stopped: '已关闭',
    starting: '正在连接',
    failed_blocked: '已阻断保护',
    check_required: '需要检查',
    error: '需要处理',
    busy: '正在处理'
  });
  const DEGRADED_REASONS = Object.freeze({
    global_direct_risk: '全局模式出口未锁定至 VPN，存在直连风险，请立即重新切换模式。',
    mode_mismatch: '核心运行模式与已保存模式不一致，请重新点击目标模式同步。',
    exit_unreachable: '上次出口检测不可达，请检查节点或上行网络后重试。',
    node_unhealthy: '当前节点最近一次测速不可用，建议切换节点或重新测速。'
  });
  const SAFE_MESSAGES = Object.freeze({
    AUTH_REQUIRED: '请先在 UFI 页面登录，再点击刷新。',
    BRIDGE_ERROR: '暂时无法连接管理服务，请确认 UFI 已登录后重试。',
    INVALID_STATUS: '管理服务返回了无法识别的状态，请点击刷新。',
    BUSY: '设备正在处理上一项操作，请稍候。',
    ENCRYPTION_UNAVAILABLE: '当前浏览器无法安全提交操作，请换用较新的手机浏览器。',
    INVALID_INPUT: '输入格式不正确，请检查后重试。',
    root_required: '需要 UFI 的 Root 管理权限，请确认高级功能已开启。',
    not_initialized: '管理组件尚未初始化，请先完成安装。',
    not_configured: '请先添加有效订阅，再开启 VPN。',
    vpn_stopped: '请先开启 VPN 再执行检测或测速。',
    probe_failed: '测速未完成，请重试。',
    probe_interrupted: '上次测速被中断，请重试。',
    mode_switch_failed: '模式切换未完成，已尝试保留原配置，请刷新状态。',
    usb_required_for_wifi_off: '未检测到 USB 有线连接，为防止失联已阻止关闭 Wi-Fi 热点。',
    wifi_control_failed: 'Wi-Fi 热点开关操作未完成，请刷新状态。',
    usb_required_for_wifi_sta: '未检测到 USB 有线连接，为防断联已阻止切换外接 Wi-Fi。',
    wifi_password_required: '请在外接 Wi-Fi 页保存原厂管理密码。',
    wifi_sta_unsupported: '当前系统缺少外接 Wi-Fi 依赖，仍可使用基础 VPN。',
    wifi_eap_unsupported: '此版本不支持 802.1X 企业认证。',
    wifi_network_conflict: '网络资源已被占用，外接 Wi-Fi 暂不可用。',
    wifi_sta_disabled: '请先点击「进入外接 Wi-Fi 模式」后再扫描附近网络。',
    wifi_sta_failed: '外接 Wi-Fi 模式切换未完成，请刷新状态。',
    wifi_scan_failed: '扫描附近 Wi-Fi 失败，请重试。',
    wifi_connect_failed: '连接外部 Wi-Fi 失败，请检查账号/密码或信号后重试。',
    wifi_subnet_conflict: '上游 Wi-Fi 网段与本机 192.168.0.0/24 冲突，已自动断开，请改连其他网段 Wi-Fi。',
    wifi_forget_failed: '移除已保存 Wi-Fi 失败，请刷新状态。',
    busy: '设备正在处理上一项操作，请稍候。',
    invalid_request: '请求无效或已过期，请刷新状态后重试。',
    replayed_request: '这项请求已经处理，请刷新状态。',
    download_failed: '订阅下载失败，已保留原配置。请检查网络或订阅链接。',
    invalid_subscription: '订阅格式或节点验证失败，已保留原配置。',
    apply_failed: '节点应用未完成，请刷新查看实际运行状态。',
    rollback_failed: '恢复尚未完成，请刷新查看运行状态后再操作。',
    invalid_node: '这个节点已经不存在，请刷新列表后重新选择。',
    control_failed: 'VPN 开关操作未完成。目标状态可能已保存，请刷新查看实际状态。',
    storage_failed: '设备保存失败，请查看提示并刷新状态。',
    insecure_storage: '管理目录权限异常，操作已停止。',
    operation_failed: '操作未完成，请查看提示并刷新状态。',
    job_interrupted: '上次操作被中断，请刷新查看恢复结果。'
  });
  const SERVER_JOB_CODES = Object.freeze({
    '需要 UFI Root 权限': 'root_required',
    '管理组件尚未初始化': 'not_initialized',
    '请先添加有效订阅，再开启 VPN': 'not_configured',
    '请先开启 VPN 再测速': 'vpn_stopped',
    '测速未完成，请重试': 'probe_failed',
    '上次测速被中断，请重试': 'probe_interrupted',
    '模式切换未完成，已尝试保留原配置': 'mode_switch_failed',
    '未检测到 USB 有线连接，为防断联已阻止关闭 Wi-Fi 热点': 'usb_required_for_wifi_off',
    '请先在网页端保存原厂管理密码': 'wifi_password_required',
    '当前设备缺少外接 Wi-Fi 所需的系统组件或权限': 'wifi_sta_unsupported',
    '外接 Wi-Fi 所需的路由表或防火墙已被占用': 'wifi_network_conflict',
    '暂不支持企业 Wi-Fi，无法验证认证服务器身份': 'wifi_eap_unsupported',
    'Wi-Fi 热点开关操作未完成，请刷新状态': 'wifi_control_failed',
    '未检测到 USB 有线连接，为防断联已阻止切换外接 Wi-Fi': 'usb_required_for_wifi_sta',
    '请先切换至外接 Wi-Fi 模式后再扫描': 'wifi_sta_disabled',
    '外接 Wi-Fi 模式切换未完成，请刷新状态': 'wifi_sta_failed',
    '扫描附近 Wi-Fi 失败，请重试': 'wifi_scan_failed',
    '连接外部 Wi-Fi 失败，请检查账号/密码或信号后重试': 'wifi_connect_failed',
    '连接外部 Wi-Fi 失败，请检查密码或信号后重试': 'wifi_connect_failed',
    '上游 Wi-Fi 网段与本机 192.168.0.0/24 冲突，已自动断开，请改连其他网段 Wi-Fi': 'wifi_subnet_conflict',
    '删除已保存 Wi-Fi 失败，请刷新状态': 'wifi_forget_failed',
    '正在处理上一项操作，请稍后重试': 'busy',
    '请求无效或已过期，请刷新页面后重试': 'invalid_request',
    '请求已处理，请刷新页面': 'replayed_request',
    '订阅下载失败，已保留原配置': 'download_failed',
    '订阅格式或节点验证失败，已保留原配置': 'invalid_subscription',
    '节点应用失败，已恢复原配置': 'apply_failed',
    '恢复未完成，请查看运行状态后重试': 'rollback_failed',
    '该节点已不存在，请刷新列表': 'invalid_node',
    'VPN 开关操作未完成，请刷新状态': 'control_failed',
    '设备保存失败': 'storage_failed',
    '管理目录权限异常，操作已停止': 'insecure_storage',
    '操作未完成，请刷新状态': 'operation_failed',
    '上次操作被中断，已尝试恢复原配置': 'job_interrupted'
  });
  function binary(bytes) { return Array.from(bytes, x => String.fromCharCode(x)).join(''); }
  function random(n) {
    const a = randomBytes(n);
    if (!(a instanceof Uint8Array) || a.length !== n) throw new Error('ENCRYPTION_UNAVAILABLE');
    return binary(a);
  }
  function b64url(s) { return forge.util.encode64(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, ''); }
  function safeMessage(err) {
    const code = typeof err === 'string' ? err : err && err.code;
    return Object.prototype.hasOwnProperty.call(SAFE_MESSAGES, code) ? SAFE_MESSAGES[code] : '操作未完成，请查看提示并刷新状态。';
  }
  function jobFailureMessage(job) {
    if (job && typeof job.code === 'string' && Object.prototype.hasOwnProperty.call(SAFE_MESSAGES, job.code)) return safeMessage(job.code);
    const message = job && job.message;
    const code = Object.prototype.hasOwnProperty.call(SERVER_JOB_CODES, message) ? SERVER_JOB_CODES[message] : 'operation_failed';
    return safeMessage(code);
  }
  function unwrap(reply) {
    if (!reply || reply.success !== true || typeof reply.content !== 'string') throw new Error('BRIDGE_ERROR');
    let parsed;
    try { parsed = JSON.parse(reply.content); } catch (_) { throw new Error('INVALID_STATUS'); }
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error('INVALID_STATUS');
    if (!parsed.ok) {
      const e = new Error(parsed.error && parsed.error.code || 'BRIDGE_ERROR');
      throw e;
    }
    return parsed;
  }
  function cleanDevice(d) {
    if (!d || typeof d !== 'object' || Array.isArray(d)) return null;
    const num = v => Number.isFinite(v) ? v : null;
    const bool = v => typeof v === 'boolean' ? v : null;
    const secOk = v => ['open', 'owe', 'wpa2', 'wpa3', 'eap'].includes(v) ? v : 'unsupported';
    const wifiScan = Array.isArray(d.wifiScan)
      ? d.wifiScan.filter(x => x && typeof x.ssid === 'string' && x.ssid.trim()).slice(0, 30).map(x => ({
          ssid: x.ssid.slice(0, 64),
          rssi: num(x.rssi) !== null ? Math.round(x.rssi) : -100,
          freq: num(x.freq) !== null ? Math.round(x.freq) : 0,
          security: secOk(String(x.security || '').toLowerCase())
        }))
      : [];
    const wifiSaved = Array.isArray(d.wifiSaved)
      ? d.wifiSaved.filter(x => x && Number.isInteger(x.id) && x.id >= 0 && typeof x.ssid === 'string' && x.ssid.trim()).slice(0, 32).map(x => ({
          id: x.id,
          ssid: x.ssid.slice(0, 64),
          security: String(x.security || '').slice(0, 16)
        }))
      : [];
    return {
      batteryPct: num(d.batteryPct) !== null ? Math.max(0, Math.min(100, Math.round(d.batteryPct))) : null,
      batteryStatus: typeof d.batteryStatus === 'string' ? d.batteryStatus.slice(0, 32) : '',
      batteryTempC: num(d.batteryTempC) !== null ? Math.round(d.batteryTempC * 10) / 10 : null,
      socTempC: num(d.socTempC) !== null ? Math.round(d.socTempC * 10) / 10 : null,
      batteryCurrentMa: num(d.batteryCurrentMa) !== null ? Math.round(d.batteryCurrentMa) : null,
      directPowerProtect: bool(d.directPowerProtect),
      usbOnline: bool(d.usbOnline),
      wifiControlConfigured: d.wifiControlConfigured === true,
      wifiApEnabled: bool(d.wifiApEnabled),
      uplinkActive: ['wifi_sta', 'cellular', 'none'].includes(d.uplinkActive) ? d.uplinkActive : '',
      wifiStaEnabled: bool(d.wifiStaEnabled),
      wifiStaConnected: bool(d.wifiStaConnected),
      wifiStaSsid: typeof d.wifiStaSsid === 'string' ? d.wifiStaSsid.slice(0, 64) : '',
      wifiStaIp: typeof d.wifiStaIp === 'string' ? d.wifiStaIp.slice(0, 32) : '',
      wifiStaRssi: num(d.wifiStaRssi) !== null ? Math.round(d.wifiStaRssi) : null,
      wifiStaFirewall: bool(d.wifiStaFirewall),
      wifiScan,
      wifiSaved
    };
  }
  function cleanStatus(value) {
    if (!value || value.ok !== true || typeof value.running !== 'boolean' || typeof value.desiredEnabled !== 'boolean' || !Array.isArray(value.nodes)) throw new Error('INVALID_STATUS');
    const s = { ok:true, installed:value.installed===true, running:value.running, desiredEnabled:value.desiredEnabled };
    s.version = typeof value.version === 'string' ? value.version.slice(0, 24) : '';
    s.state = Object.prototype.hasOwnProperty.call(STATES, value.state) ? value.state : (value.running ? 'running' : 'stopped');
    s.routingMode = value.routingMode === 'global' ? 'global' : 'rule';
    s.activeMode = value.activeMode === 'global' || value.activeMode === 'rule' ? value.activeMode : '';
    s.globalTarget = typeof value.globalTarget === 'string' ? value.globalTarget.slice(0, 64) : '';
    s.degradedReason = typeof value.degradedReason === 'string' ? value.degradedReason.slice(0, 64) : '';
    s.healthCheckedAt = typeof value.healthCheckedAt === 'string' ? value.healthCheckedAt.slice(0, 64) : '';
    s.nodes = value.nodes.filter(n => n && typeof n.id === 'string' && /^n-[a-f0-9]{8,128}$/.test(n.id) && typeof n.name === 'string').slice(0, 1024).map(n => ({ id: n.id, name: n.name.slice(0, 256), type: String(n.type || '').slice(0, 32), delay: Number.isFinite(n.delay) && n.delay >= 0 ? Math.round(n.delay) : null, alive: typeof n.alive === 'boolean' ? n.alive : null }));
    s.selectedId = value.selectedId === 'Auto' || s.nodes.some(n => n.id === value.selectedId) ? value.selectedId : 'Auto';
    s.activeId = typeof value.activeId === 'string' ? value.activeId : '';
    s.subscription = { configured: value.subscription && value.subscription.configured === true, updatedAt: typeof value.subscription?.updatedAt === 'string' ? value.subscription.updatedAt : '', host: typeof value.subscription?.host === 'string' ? value.subscription.host.slice(0, 255) : '', nodeCount: s.nodes.length };
    s.job = value.job && typeof value.job === 'object' ? { id: String(value.job.id || '').slice(0, 120), kind: String(value.job.kind || ''), nodeId: typeof value.job.nodeId === 'string' ? value.job.nodeId.slice(0, 128) : '', status: ['running', 'succeeded', 'failed'].includes(value.job.status) ? value.job.status : 'failed', message: typeof value.job.message === 'string' ? value.job.message.slice(0, 300) : '', code: typeof value.job.code === 'string' ? value.job.code : '' } : null;
    s.device = cleanDevice(value.device);
    s.publicKeyPem = typeof value.publicKeyPem === 'string' ? value.publicKeyPem : '';
    s.serverTime = Number.isFinite(value.serverTime) ? value.serverTime : null;
    s.message = typeof value.message === 'string' ? value.message.slice(0, 300) : '';
    return s;
  }
  function displayNode(status) { const n = status.nodes.find(n => n.id === status.activeId) || status.nodes.find(n => n.id === status.selectedId); return n ? n.name : status.selectedId === 'Auto' ? '自动选择' : '等待连接'; }
  function validateAction(action, data) {
    if (action === 'set-device-password') {
      if (typeof data.password !== 'string' || /[\x00-\x1f\x7f]/.test(data.password) || forge.util.encodeUtf8(data.password).length > 256) throw new Error('INVALID_INPUT');
      return {password:data.password};
    }
    if (action === 'set-enabled' && typeof data.enabled === 'boolean') return { enabled: data.enabled };
    if (action === 'set-wifi-ap' && typeof data.enabled === 'boolean') return { enabled: data.enabled };
    if (action === 'set-uplink' && (data.uplink === 'cellular' || data.uplink === 'wifi_sta')) {
      const out = { uplink: data.uplink };
      if (typeof data.restoreAp === 'boolean') out.restoreAp = data.restoreAp;
      return out;
    }
    if (action === 'wifi-scan') return {};
    if (action === 'wifi-connect') {
      const ssid = typeof data.ssid === 'string' ? data.ssid : '';
      const security = typeof data.security === 'string' ? data.security : '';
      const password = typeof data.password === 'string' ? data.password : '';
      const ssidBytes = forge.util.encodeUtf8(ssid).length;
      if (ssidBytes < 1 || ssidBytes > 64 || /[\x00-\x1f\x7f]/.test(ssid)) throw new Error('INVALID_INPUT');
      if (security === 'open' || security === 'owe') {
        if (password) throw new Error('INVALID_INPUT');
        return { ssid, security };
      }
      if (security === 'wpa2' || security === 'wpa3') {
        const pwBytes = forge.util.encodeUtf8(password).length;
        if (pwBytes < 8 || pwBytes > 63 || /[\x00-\x1f\x7f]/.test(password)) throw new Error('INVALID_INPUT');
        return { ssid, security, password };
      }
      throw new Error('INVALID_INPUT');
    }
    if (action === 'wifi-forget' && Number.isInteger(data.networkId) && data.networkId >= 0 && data.networkId <= 65535) {
      return { networkId: data.networkId };
    }
    if (action === 'set-mode' && (data.mode === 'rule' || data.mode === 'global')) {
      const out = { mode: data.mode };
      if (typeof data.closeDirect === 'boolean') out.closeDirect = data.closeDirect;
      return out;
    }
    if (action === 'check-health' || action === 'probe-nodes') return {};
    if (action === 'probe-node' && typeof data.id === 'string' && /^n-[a-f0-9]{16,64}$/.test(data.id)) return { id: data.id };
    if (action === 'select' && typeof data.id === 'string' && (data.id === 'Auto' || /^n-[a-f0-9]{8,128}$/.test(data.id))) return { id: data.id };
    if (action === 'update-subscription' && typeof data.url === 'string' && data.url.length <= 8192) {
      if (data.url && !/^https:\/\//i.test(data.url)) throw new Error('INVALID_INPUT');
      return { url: data.url };
    }
    throw new Error('INVALID_INPUT');
  }
  function envelope(publicKeyPem, action, data, now) {
    const fields = validateAction(action, data || {});
    const key = random(32), iv = random(12), nonce = b64url(random(16));
    const plain = forge.util.encodeUtf8(JSON.stringify({ v: 1, issuedAt: Math.round(now), nonce, action, ...fields }));
    const cipher = forge.cipher.createCipher('AES-GCM', key);
    cipher.start({ iv, additionalData: LABEL, tagLength: 128 });
    cipher.update(forge.util.createBuffer(plain));
    if (!cipher.finish()) throw new Error('ENCRYPTION_UNAVAILABLE');
    let pub;
    try { pub = forge.pki.publicKeyFromPem(publicKeyPem); } catch (_) { throw new Error('ENCRYPTION_UNAVAILABLE'); }
    const wrapped = pub.encrypt(key, 'RSA-OAEP', { md: forge.md.sha256.create(), mgf1: { md: forge.md.sha256.create() }, label: LABEL, seed: random(32) });
    const wrappedEnvelope = { v: 1, key: forge.util.encode64(wrapped), iv: forge.util.encode64(iv), data: forge.util.encode64(cipher.output.getBytes() + cipher.mode.tag.getBytes()) };
    return b64url(forge.util.encodeUtf8(JSON.stringify(wrappedEnvelope)));
  }
  function createBridge(rootShell, options = {}) {
    let offset = 0;
    return {
      async status() { const raw = unwrap(await rootShell('/data/adb/u30pro-vpn/webctl status', 10000)); const s = cleanStatus(raw); if (s.serverTime !== null) offset = s.serverTime - Date.now(); return s; },
      async request(status, action, data) {
        const payload = envelope(status.publicKeyPem, action, data, Date.now() + offset);
        if (!/^[A-Za-z0-9_-]+$/.test(payload)) throw new Error('ENCRYPTION_UNAVAILABLE');
        const raw = unwrap(await rootShell("/data/adb/u30pro-vpn/webctl request '" + payload + "'", 15000));
        return raw;
      }
    };
  }
  return Object.freeze({ STATES, DEGRADED_REASONS, safeMessage, jobFailureMessage, unwrap, cleanStatus, displayNode, validateAction, envelope, createBridge });
}
