package com.codex.u30vpn.installer;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.StandardCopyOption;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.UUID;

/** Platform-independent integrity and installation-result policy. */
public final class InstallerCore {
    private InstallerCore() { }
    public enum Phase { READY, EXTRACTING, AUTHORIZING, INSTALLING, STAGED, REBOOTING, REVIEW, UNKNOWN, ERROR }
    public enum Source { FRESH, V130, CONFLICT, UNSUPPORTED, UNKNOWN }

    // Official v1.3.0 Magisk ZIP. These are just an early filter. u30setup
    // verifies the installed files, journal, VPN state and data before staging.
    private static final String V130_MANIFEST = "0769e6e6f4a14814766523471db872a395502f0fdaa3ef8c6ca38163ac7b46fb";
    private static final String V130_PROP = "5440c6c67ebd3d847bee128195ee92d232212b4eae444bdd4920abc06bd6c9b0";

    // Updating the installer APK preserves its SharedPreferences. v1.3.0
    // left staged=true even after a successful boot and did not store a hash.
    public static Phase restoredPhase(boolean pending, boolean staged, int before, int now,
                                      String stagedHash, String currentHash) {
        if (pending) return Phase.UNKNOWN;
        if (!staged) return Phase.READY;
        if (before < 0 || now < 0 || before == now) return Phase.STAGED;
        return currentHash.equals(stagedHash) ? Phase.REVIEW : Phase.READY;
    }

    public static final class Session {
        private Phase phase = Phase.READY;
        public synchronized Phase phase() { return phase; }
        public synchronized boolean beginInstall() {
            if (phase != Phase.READY && phase != Phase.ERROR) return false;
            phase = Phase.EXTRACTING;
            return true;
        }
        public synchronized boolean beginReboot() {
            if (phase != Phase.STAGED) return false;
            phase = Phase.REBOOTING;
            return true;
        }
        public synchronized void finish(Phase next) { phase = next; }
    }

    public static String shellQuote(String argument) {
        if (argument == null || argument.indexOf('\0') >= 0) throw new IllegalArgumentException("Invalid shell argument");
        return "'" + argument.replace("'", "'\\''") + "'";
    }
    public static String installCommand(String path) {
        if (path == null || !path.startsWith("/")) throw new IllegalArgumentException("Absolute private path required");
        return "magisk --install-module " + shellQuote(path);
    }
    public static String preflightCommand() {
        return "live=/data/adb/modules/codex_u30pro_vpn; stage=/data/adb/modules_update/codex_u30pro_vpn; "
                + "for p in /data/adb/modules /data/adb/modules_update \"$live\"; do [ ! -L \"$p\" ] || exit 43; done; "
                + "for p in \"$stage\" \"$live/update\" \"$live/remove\" \"$live/disable\"; do "
                + "[ ! -e \"$p\" ] && [ ! -L \"$p\" ] || exit 42; done; "
                + "if [ ! -e \"$live\" ]; then echo U30PRO_PREFLIGHT_FRESH; exit 0; fi; "
                + "cd \"$live\" || exit 43; "
                + "for p in manifest.json module.prop; do [ -f \"$p\" ] && [ ! -L \"$p\" ] || exit 43; done; "
                + "/system/bin/sha256sum manifest.json module.prop";
    }
    public static Source classifySource(int exit, String output, boolean uncertain, boolean overflow) {
        if (uncertain || overflow || output == null) return Source.UNKNOWN;
        if (exit == 42) return Source.CONFLICT;
        if (exit == 43) return Source.UNSUPPORTED;
        if (exit != 0) return Source.UNKNOWN;
        String[] lines = output.split("\\r?\\n");
        if (lines.length == 1 && lines[0].equals("U30PRO_PREFLIGHT_FRESH")) return Source.FRESH;
        if (lines.length != 2) return Source.UNKNOWN;
        if (lines[0].matches(V130_MANIFEST + " +\\*?manifest\\.json") &&
                lines[1].matches(V130_PROP + " +\\*?module\\.prop")) return Source.V130;
        return Source.UNSUPPORTED;
    }

    // Only translate fixed u30setup error codes. Never display captured output.
    public static String failureSummary(String output) {
        if (output != null) {
            if (output.contains("\"code\":\"upgrade_vpn_active\"")) return "请先关闭 VPN，等状态变为已关闭后重试。";
            if (output.contains("\"code\":\"upgrade_data_invalid\"")) return "请等待任务完成。若仍失败，请检查旧版配置，勿卸载。";
            if (output.contains("\"code\":\"upgrade_source_invalid\"")) return "未能核实原版 1.3.0，请保留现有安装。";
            if (output.contains("\"code\":\"upgrade_backup_exists\"")) return "检测到已有升级备份。请先核实上次升级，勿删除备份。";
            if (output.contains("\"code\":\"busy\"")) return "设备正忙，请等待其他任务结束再试。";
            if (output.contains("\"code\":\"existing_installation\"")) return "已有部署无法升级，请保留现状并检查 Magisk。";
            if (output.contains("\"code\":\"offline_core_invalid\"")) return "本地核心校验失败，请核对下载文件。";
            if (output.contains("\"code\":\"insufficient_space\"")) return "设备空间不足，请腾出空间后重试。";
        }
        return "安装未完成，请检查固件、网络和 Magisk 日志。";
    }
    public static boolean supportedVersion(String output) {
        String value = output == null ? "" : output.trim();
        if (!value.matches("[0-9]{5,9}")) return false;
        try { return Integer.parseInt(value) >= 28100; }
        catch (NumberFormatException invalid) { return false; }
    }
    public static boolean supportsInstall(String output) {
        return output != null && java.util.regex.Pattern.compile("(?m)^\\s*--install-module\\s+ZIP(?:\\s|$)").matcher(output).find();
    }
    public static boolean rootGranted(int exit, String output, boolean uncertain, boolean overflow) {
        return !uncertain && !overflow && exit == 0 && output != null && output.trim().equals("0");
    }
    public static Phase classifyInstall(int exit, String output, boolean uncertain, boolean overflow) {
        if (uncertain || overflow) return Phase.UNKNOWN;
        if (exit != 0) return Phase.ERROR;
        if (output != null) {
            for (String line : output.split("\\r?\\n")) {
                if (line.equals("U30PRO_MODULE_STAGED")) return Phase.STAGED;
            }
        }
        return Phase.UNKNOWN;
    }

    /** Failed/truncated/oversized copies never replace a previously verified private ZIP. */
    public static File verifyAndCopy(InputStream source, File directory, String expectedHash, long expectedBytes) throws IOException {
        if (expectedBytes <= 0 || expectedHash == null || !expectedHash.matches("[0-9a-f]{64}")) throw new IOException("Invalid asset pins");
        File base = directory.getCanonicalFile();
        if (!base.isDirectory()) throw new IOException("Private directory unavailable");
        File target = new File(base, "u30pro-module.zip");
        if (Files.isSymbolicLink(target.toPath())) throw new IOException("Unsafe asset target");
        File temporary = new File(base, ".module-" + UUID.randomUUID().toString() + ".tmp");
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            long total = 0;
            try (FileOutputStream output = new FileOutputStream(temporary)) {
                byte[] block = new byte[8192];
                int count;
                while ((count = source.read(block)) != -1) {
                    if (count == 0) continue;
                    if (count > expectedBytes - total) throw new IOException("Asset size mismatch");
                    total += count;
                    digest.update(block, 0, count);
                    output.write(block, 0, count);
                }
                if (total != expectedBytes || !hex(digest.digest()).equals(expectedHash)) throw new IOException("Asset checksum mismatch");
                output.getFD().sync();
            }
            if (Files.getFileStore(base.toPath()).supportsFileAttributeView("posix")) {
                Files.setPosixFilePermissions(temporary.toPath(), java.nio.file.attribute.PosixFilePermissions.fromString("rw-------"));
            }
            Files.move(temporary.toPath(), target.toPath(), StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING);
            return target;
        } catch (NoSuchAlgorithmException impossible) {
            throw new IOException("SHA-256 unavailable", impossible);
        } finally {
            Files.deleteIfExists(temporary.toPath());
        }
    }
    private static String hex(byte[] bytes) {
        StringBuilder value = new StringBuilder(bytes.length * 2);
        for (byte b : bytes) value.append(Character.forDigit((b >>> 4) & 15, 16)).append(Character.forDigit(b & 15, 16));
        return value.toString();
    }
}
