package manager

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func processIdentity(pid int) (string, string) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return "", ""
	}
	index := strings.LastIndex(string(b), ")")
	if index < 0 {
		return "", ""
	}
	parts := strings.Fields(string(b)[index+1:])
	if len(parts) < 20 {
		return "", ""
	}
	boot, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return parts[19], strings.TrimSpace(string(boot))
}
func (m *Manager) readJob() (jobDisk, error) {
	var j jobDisk
	b, err := readBounded(m.webPath("job.json"), 8192)
	if err != nil || json.Unmarshal(b, &j) != nil || !jobIDPattern.MatchString(j.ID) {
		return j, fail("storage_failed")
	}
	return j, nil
}
func (m *Manager) writeJob(j jobDisk) error {
	b, err := json.Marshal(j)
	if err != nil {
		return fail("storage_failed")
	}
	return atomicWrite(m.webPath("job.json"), b, 0600)
}
func (m *Manager) reapJob() {
	j, err := m.readJob()
	if err != nil || j.Status != "running" {
		return
	}
	start, boot := processIdentity(j.PID)
	alive := j.PID > 0 && start != "" && start == j.ProcessStart && boot == j.BootID
	if alive {
		return
	}
	if j.PID == 0 && m.Now().UnixMilli()-j.CreatedAt < 3000 {
		return
	}
	j.Status = "failed"
	j.Message = SafeError("job_interrupted").Error.Message
	if j.Kind == "probe-nodes" || j.Kind == "probe-node" {
		j.Message = SafeError("probe_interrupted").Error.Message
	}
	m.writeJob(j)
	os.Remove(m.webPath("job-request.json"))
}

type RequestResult struct {
	OK  bool `json:"ok"`
	Job Job  `json:"job"`
}

func storeWorkerPayload(job *jobDisk, r Request, encoded string) ([]byte, error) {
	if r.Action == "wifi-connect" || r.Action == "update-subscription" {
		job.EnvelopeSHA256 = digest([]byte(encoded))
		return json.Marshal(encoded)
	}
	return json.Marshal(r)
}

func (m *Manager) workerPayload(job jobDisk, b []byte) (Request, error) {
	if job.Kind == "wifi-connect" || job.Kind == "update-subscription" {
		var encoded string
		if strictJSON(b, &encoded) != nil || digest([]byte(encoded)) != job.EnvelopeSHA256 {
			return Request{}, fail("invalid_request")
		}
		key, err := m.privateKey()
		if err != nil {
			return Request{}, err
		}
		// Queue already checked freshness and consumed the nonce while holding
		// manager.lock. Check the same encrypted bytes at their acceptance time.
		return Decrypt(encoded, key, time.UnixMilli(job.CreatedAt))
	}
	var r Request
	err := strictJSON(b, &r)
	return r, err
}

func (m *Manager) Queue(encoded string) (RequestResult, error) {
	out := RequestResult{}
	if err := m.storageReady(); err != nil {
		return out, err
	}
	unlock, err := acquireLock(m.webPath("manager.lock"), false)
	if err != nil {
		return out, err
	}
	defer unlock()
	if err = m.recoverTransaction(); err != nil {
		return out, err
	}
	m.reapJob()
	if j, e := m.readJob(); e == nil && j.Status == "running" {
		return out, fail("busy")
	}
	key, err := m.privateKey()
	if err != nil {
		return out, err
	}
	acceptedAt := m.Now()
	r, err := Decrypt(encoded, key, acceptedAt)
	if err != nil {
		return out, err
	}
	if err = m.rememberNonce(r.Nonce); err != nil {
		return out, err
	}
	idBytes := make([]byte, 16)
	if _, err = rand.Read(idBytes); err != nil {
		return out, fail("storage_failed")
	}
	id := hex.EncodeToString(idBytes)
	if r.Action == "set-device-password" {
		// Synchronous under manager.lock. Never put the password in a worker
		// request, command line, state, job record or response.
		if err = m.saveDevicePassword(r.Password); err != nil {
			return out, err
		}
		msg := "已在设备上保存原厂管理密码，尚未验证"
		if r.Password == "" {
			msg = "已清除本机保存的原厂管理密码"
		}
		job := jobDisk{Job: Job{ID: id, Kind: r.Action, Status: "succeeded", Message: msg}, CreatedAt: m.Now().UnixMilli()}
		if err = m.writeJob(job); err != nil {
			return out, err
		}
		return RequestResult{OK: true, Job: job.Job}, nil
	}
	job := jobDisk{Job: Job{ID: id, Kind: r.Action, Status: "running", Message: "正在处理"}, CreatedAt: acceptedAt.UnixMilli()}
	requestBytes, err := storeWorkerPayload(&job, r, encoded)
	if err != nil {
		return out, fail("storage_failed")
	}
	if err = atomicWrite(m.webPath("job-request.json"), requestBytes, 0600); err != nil {
		return out, err
	}
	switch r.Action {
	case "probe-nodes", "probe-node":
		job.Message = "正在测速"
	case "set-mode":
		job.Message = "正在切换路由模式"
	case "set-wifi-ap":
		job.Message = "正在切换 Wi-Fi 热点"
	case "check-health":
		job.Message = "正在检测出口连通性"
	case "set-uplink":
		job.Message = "正在切换上行网络"
	case "wifi-scan":
		job.Message = "正在扫描附近 Wi-Fi"
	case "wifi-connect":
		job.Message = "正在连接外部 Wi-Fi"
	case "wifi-forget":
		job.Message = "正在移除已保存 Wi-Fi"
	}
	if r.Action == "probe-node" {
		job.NodeID = r.ID
	}
	if err = m.writeJob(job); err != nil {
		os.Remove(m.webPath("job-request.json"))
		return out, err
	}
	executable := filepath.Join(m.Base, "webctl")
	cmd := exec.Command(executable, "worker", id)
	detach(cmd)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	cmd.Stdin = nil
	if err = cmd.Start(); err != nil {
		job.Status = "failed"
		job.Message = SafeError("operation_failed").Error.Message
		m.writeJob(job)
		os.Remove(m.webPath("job-request.json"))
		return out, fail("operation_failed")
	}
	job.PID = cmd.Process.Pid
	job.ProcessStart, job.BootID = processIdentity(job.PID)
	if job.ProcessStart == "" {
		job.PID = 0
	}
	if err = m.writeJob(job); err != nil {
		cmd.Process.Kill()
		cmd.Process.Wait()
		os.Remove(m.webPath("job-request.json"))
		return out, err
	}
	cmd.Process.Release()
	return RequestResult{OK: true, Job: job.Job}, nil
}
func (m *Manager) Worker(id string) error {
	if !jobIDPattern.MatchString(id) {
		return fail("invalid_request")
	}
	if err := m.storageReady(); err != nil {
		return err
	}
	unlock, err := acquireLock(m.webPath("manager.lock"), true)
	if err != nil {
		return err
	}
	defer unlock()
	j, err := m.readJob()
	if err != nil || j.ID != id || j.Status != "running" {
		return fail("invalid_request")
	}
	j.PID = os.Getpid()
	j.ProcessStart, j.BootID = processIdentity(j.PID)
	if err = m.writeJob(j); err != nil {
		return err
	}
	b, err := readBounded(m.webPath("job-request.json"), MaxEnvelope+2)
	invalidJob := func() error {
		j.Status = "failed"
		j.Message = SafeError("invalid_request").Error.Message
		if err := m.writeJob(j); err != nil {
			return err
		}
		os.Remove(m.webPath("job-request.json"))
		return fail("invalid_request")
	}
	if err != nil {
		return invalidJob()
	}
	r, err := m.workerPayload(j, b)
	if err != nil || j.Kind != r.Action || r.Action == "set-device-password" {
		return invalidJob()
	}
	if r.Action == "probe-nodes" && !probeRequestShape(b) {
		return fail("invalid_request")
	}
	if r.Action == "check-health" && !exactProbeFields(b, "v", "issuedAt", "nonce", "action") {
		return fail("invalid_request")
	}
	if r.Action == "wifi-scan" && !exactProbeFields(b, "v", "issuedAt", "nonce", "action") {
		return fail("invalid_request")
	}
	if r.Action == "probe-node" || j.Kind == "probe-node" {
		if !singleProbeRequestShape(b) || j.Kind != "probe-node" || j.NodeID != r.ID {
			return invalidJob()
		}
	}
	defer func() { os.Remove(m.webPath("job-request.json")) }()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	doneMsg, err := m.performWithMessage(ctx, r)
	if err != nil {
		j.Status = "failed"
		j.Message = SafeError(ErrorCode(err)).Error.Message
	} else {
		j.Status = "succeeded"
		j.Message = "操作已完成"
		if doneMsg != "" {
			j.Message = doneMsg
		} else if r.Action == "probe-nodes" {
			j.Message = "测速已完成"
		} else if r.Action == "probe-node" {
			j.Message = "单节点测速已完成"
		}
	}
	if writeErr := m.writeJob(j); writeErr != nil {
		return writeErr
	}
	return err
}
