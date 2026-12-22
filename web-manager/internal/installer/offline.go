package installer

import (
	"bytes"
	"io"
	"os"
)

// A single optional, public upstream file. No directory scans or caller paths.
const offlineCorePath = "/sdcard/Download/mihomo-android-arm64-v8-v1.19.32.gz"

func loadOfflineCore(source string, pin corePin, target string) (bool, error) {
	info, err := os.Lstat(source)
	if os.IsNotExist(err) || os.IsPermission(err) {
		return false, nil
	}
	invalid := problem("offline_core_invalid")
	if err != nil || !info.Mode().IsRegular() || info.Size() != pin.CompressedBytes || pin.CompressedBytes < 1 || pin.CompressedBytes > 32<<20 {
		return true, invalid
	}
	f, err := openCoreSource(source)
	if os.IsPermission(err) {
		return false, nil
	}
	if err != nil {
		return true, invalid
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return true, invalid
	}
	// Authenticate the exact compressed bytes before parsing untrusted input.
	data, err := io.ReadAll(io.LimitReader(f, pin.CompressedBytes+1))
	if err != nil || int64(len(data)) != pin.CompressedBytes || sum(data) != pin.CompressedSHA256 {
		return true, invalid
	}
	if err := unpackPinned(bytes.NewReader(data), pin, target); err != nil {
		if ErrorCode(err) == "download_failed" {
			return true, invalid
		}
		return true, err
	}
	return true, nil
}
