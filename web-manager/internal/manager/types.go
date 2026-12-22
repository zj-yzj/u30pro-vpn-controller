package manager

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"u30pro/webmanager/internal/subscription"
)

const BasePath = "/data/adb/u30pro-vpn"
const Version = "2.2.0-rc.1"
const MaxEnvelope = 24576
const envelopeLabel = "u30pro-vpn-web-v1"

const (
	ModeRule   = "rule"
	ModeGlobal = "global"
)

const (
	UplinkCellular = "cellular"
	UplinkWifiSTA  = "wifi_sta"
)

type Envelope struct {
	V    int    `json:"v"`
	Key  string `json:"key"`
	IV   string `json:"iv"`
	Data string `json:"data"`
}
type Request struct {
	V           int    `json:"v"`
	IssuedAt    int64  `json:"issuedAt"`
	Nonce       string `json:"nonce"`
	Action      string `json:"action"`
	Enabled     *bool  `json:"enabled,omitempty"`
	ID          string `json:"id,omitempty"`
	URL         string `json:"url,omitempty"`
	Mode        string `json:"mode,omitempty"`
	CloseDirect *bool  `json:"closeDirect,omitempty"`
	Uplink      string `json:"uplink,omitempty"`
	RestoreAP   *bool  `json:"restoreAp,omitempty"`
	SSID        string `json:"ssid,omitempty"`
	Security    string `json:"security,omitempty"`
	Identity    string `json:"identity,omitempty"`
	Password    string `json:"password,omitempty"`
	EapMethod   string `json:"eapMethod,omitempty"`
	NetworkID   *int   `json:"networkId,omitempty"`
}
type State struct {
	Schema           int                 `json:"schema"`
	DesiredEnabled   bool                `json:"desiredEnabled"`
	RoutingMode      string              `json:"routingMode,omitempty"`
	SelectedID       string              `json:"selectedId"`
	RuleSelectedID   string              `json:"ruleSelectedId,omitempty"`
	GlobalSelectedID string              `json:"globalSelectedId,omitempty"`
	SubscriptionURL  string              `json:"subscriptionUrl,omitempty"`
	UpdatedAt        string              `json:"updatedAt,omitempty"`
	Nodes            []subscription.Node `json:"nodes"`
	Message          string              `json:"message,omitempty"`
	HealthOK         *bool               `json:"healthOk,omitempty"`
	HealthCheckedAt  string              `json:"healthCheckedAt,omitempty"`
	DegradedReason   string              `json:"degradedReason,omitempty"`
}
type Job struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	NodeID       string `json:"nodeId,omitempty"`
	Status       string `json:"status"`
	Message      string `json:"message"`
	PID          int    `json:"-"`
	ProcessStart string `json:"-"`
	BootID       string `json:"-"`
	CreatedAt    int64  `json:"-"`
}
type jobDisk struct {
	Job
	EnvelopeSHA256 string `json:"envelopeSha256,omitempty"`
	PID            int    `json:"pid"`
	ProcessStart   string `json:"processStart"`
	BootID         string `json:"bootId"`
	CreatedAt      int64  `json:"createdAt"`
}
type PublicNode struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Type  string  `json:"type"`
	Delay *uint16 `json:"delay"`
	Alive *bool   `json:"alive"`
}
type PublicSubscription struct {
	Configured bool   `json:"configured"`
	UpdatedAt  string `json:"updatedAt"`
	Host       string `json:"host"`
	NodeCount  int    `json:"nodeCount"`
}
type WifiScanItem struct {
	SSID     string `json:"ssid"`
	RSSI     int    `json:"rssi"`
	Freq     int    `json:"freq"`
	Security string `json:"security"`
}
type WifiSavedNetwork struct {
	ID       int    `json:"id"`
	SSID     string `json:"ssid"`
	Security string `json:"security"`
}
type DeviceHealth struct {
	WifiControlConfigured bool               `json:"wifiControlConfigured"`
	BatteryPct            *int               `json:"batteryPct,omitempty"`
	BatteryStatus         string             `json:"batteryStatus,omitempty"`
	BatteryTempC          *float64           `json:"batteryTempC,omitempty"`
	SocTempC              *float64           `json:"socTempC,omitempty"`
	BatteryCurrentMa      *int               `json:"batteryCurrentMa,omitempty"`
	DirectPowerProtect    *bool              `json:"directPowerProtect,omitempty"`
	UsbOnline             *bool              `json:"usbOnline,omitempty"`
	WifiAPEnabled         *bool              `json:"wifiApEnabled,omitempty"`
	UplinkActive          string             `json:"uplinkActive,omitempty"`
	WifiStaEnabled        *bool              `json:"wifiStaEnabled,omitempty"`
	WifiStaConnected      *bool              `json:"wifiStaConnected,omitempty"`
	WifiStaSSID           string             `json:"wifiStaSsid,omitempty"`
	WifiStaIP             string             `json:"wifiStaIp,omitempty"`
	WifiStaRSSI           *int               `json:"wifiStaRssi,omitempty"`
	WifiStaFirewall       *bool              `json:"wifiStaFirewall,omitempty"`
	WifiScan              []WifiScanItem     `json:"wifiScan,omitempty"`
	WifiSaved             []WifiSavedNetwork `json:"wifiSaved,omitempty"`
}
type Status struct {
	OK              bool               `json:"ok"`
	Version         string             `json:"version,omitempty"`
	Installed       bool               `json:"installed"`
	DesiredEnabled  bool               `json:"desiredEnabled"`
	Running         bool               `json:"running"`
	State           string             `json:"state"`
	RoutingMode     string             `json:"routingMode"`
	ActiveMode      string             `json:"activeMode,omitempty"`
	GlobalTarget    string             `json:"globalTarget,omitempty"`
	DegradedReason  string             `json:"degradedReason,omitempty"`
	HealthCheckedAt string             `json:"healthCheckedAt,omitempty"`
	SelectedID      string             `json:"selectedId"`
	ActiveID        string             `json:"activeId"`
	Nodes           []PublicNode       `json:"nodes"`
	Subscription    PublicSubscription `json:"subscription"`
	Job             *Job               `json:"job"`
	Device          *DeviceHealth      `json:"device,omitempty"`
	PublicKeyPEM    string             `json:"publicKeyPem"`
	Message         string             `json:"message"`
	ServerTime      int64              `json:"serverTime"`
}
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type ErrorResult struct {
	OK    bool      `json:"ok"`
	Error ErrorInfo `json:"error"`
}
type codeError string

func (e codeError) Error() string { return string(e) }
func fail(code string) error      { return codeError(code) }
func ErrorCode(err error) string {
	var e codeError
	if errors.As(err, &e) {
		return string(e)
	}
	return "operation_failed"
}
func SafeError(code string) ErrorResult {
	messages := map[string]string{
		"root_required":             "需要 UFI Root 权限",
		"not_initialized":           "管理组件尚未初始化",
		"busy":                      "正在处理上一项操作，请稍后重试",
		"invalid_request":           "请求无效或已过期，请刷新页面后重试",
		"replayed_request":          "请求已处理，请刷新页面",
		"download_failed":           "订阅下载失败，已保留原配置",
		"invalid_subscription":      "订阅格式或节点验证失败，已保留原配置",
		"apply_failed":              "节点应用失败，已恢复原配置",
		"rollback_failed":           "恢复未完成，请查看运行状态后重试",
		"invalid_node":              "该节点已不存在，请刷新列表",
		"control_failed":            "VPN 开关操作未完成，请刷新状态",
		"storage_failed":            "设备保存失败",
		"insecure_storage":          "管理目录权限异常，操作已停止",
		"operation_failed":          "操作未完成，请刷新状态",
		"job_interrupted":           "上次操作被中断，已尝试恢复原配置",
		"not_configured":            "请先添加有效订阅，再开启 VPN",
		"vpn_stopped":               "请先开启 VPN 再测速",
		"probe_failed":              "测速未完成，请重试",
		"probe_interrupted":         "上次测速被中断，请重试",
		"mode_switch_failed":        "模式切换未完成，已尝试保留原配置",
		"usb_required_for_wifi_off": "未检测到 USB 有线连接，为防断联已阻止关闭 Wi-Fi 热点",
		"wifi_control_failed":       "Wi-Fi 热点开关操作未完成，请刷新状态",
		"wifi_password_required":    "请先在网页端保存原厂管理密码",
		"wifi_sta_unsupported":      "当前设备缺少外接 Wi-Fi 所需的系统组件或权限",
		"wifi_network_conflict":     "外接 Wi-Fi 所需的路由表或防火墙已被占用",
		"wifi_eap_unsupported":      "暂不支持企业 Wi-Fi，无法验证认证服务器身份",
		"usb_required_for_wifi_sta": "未检测到 USB 有线连接，为防断联已阻止切换外接 Wi-Fi",
		"wifi_sta_disabled":         "请先切换至外接 Wi-Fi 模式后再扫描",
		"wifi_sta_failed":           "外接 Wi-Fi 模式切换未完成，请刷新状态",
		"wifi_scan_failed":          "扫描附近 Wi-Fi 失败，请重试",
		"wifi_connect_failed":       "连接外部 Wi-Fi 失败，请检查账号/密码或信号后重试",
		"wifi_subnet_conflict":      "上游 Wi-Fi 网段与本机 192.168.0.0/24 冲突，已自动断开，请改连其他网段 Wi-Fi",
		"wifi_forget_failed":        "删除已保存 Wi-Fi 失败，请刷新状态",
	}
	message, ok := messages[code]
	if !ok {
		code = "operation_failed"
		message = messages[code]
	}
	return ErrorResult{false, ErrorInfo{code, message}}
}

type Controller interface {
	Snapshot(context.Context) (NativeSnapshot, error)
	Refresh(context.Context) error
	Select(context.Context, string) error
	Health(context.Context) error
	Probe(context.Context) error
	ProbeNode(context.Context, string) error
	SwitchMode(ctx context.Context, configPath, expectedMode, selectedID string, closeDirect bool) (int, error)
	ResetConnectionsAndDNS(context.Context) error
}
type NativeSnapshot struct {
	Running   bool
	Mode      string
	GlobalNow string
	GlobalAll []string
	Selected  string
	Active    string
	Nodes     map[string]NativeNode
}
type NativeNode struct {
	Delay *uint16
	Alive *bool
}
type Manager struct {
	Base         string
	Now          func() time.Time
	Core         Controller
	Control      func(context.Context, string) error
	Fetch        func(context.Context, string) ([]byte, error)
	FetchProxy   func(context.Context, string, string) ([]byte, error)
	Validate     func(context.Context, []map[string]any) error
	DeviceProbe  func(context.Context) *DeviceHealth
	WifiToggle   func(context.Context, bool) error
	UplinkSwitch func(context.Context, string, bool) (string, error)
	WifiScan     func(context.Context) ([]WifiScanItem, error)
	WifiConnect  func(context.Context, string, string, string, string, string) (string, error)
	WifiForget   func(context.Context, int) error
	Test         bool
}

func New() *Manager {
	m := &Manager{Base: BasePath, Now: time.Now}
	m.Core = &UnixController{Socket: filepath.Join(BasePath, "controller.sock"), BaseDir: BasePath}
	m.Control = m.control
	m.Fetch = Download
	m.FetchProxy = DownloadViaProxy
	m.Validate = m.validate
	m.DeviceProbe = readDeviceHealth
	m.WifiToggle = setWifiAP
	m.UplinkSwitch = switchUplink
	m.WifiScan = scanWifiSTA
	m.WifiConnect = connectWifiSTA
	m.WifiForget = forgetWifiSTA
	return m
}
func NewForTest(base string) *Manager         { return &Manager{Base: base, Now: time.Now, Test: true} }
func (m *Manager) webPath(name string) string { return filepath.Join(m.Base, "web", name) }
func (m *Manager) providerPath() string       { return filepath.Join(m.Base, "cache", "provider.yaml") }
func (m *Manager) configPath(mode string) string {
	if mode == ModeGlobal {
		return filepath.Join(m.Base, "config-global.yaml")
	}
	return filepath.Join(m.Base, "config-rule.yaml")
}
func normalizeMode(mode string) string {
	if mode == ModeGlobal {
		return ModeGlobal
	}
	return ModeRule
}
