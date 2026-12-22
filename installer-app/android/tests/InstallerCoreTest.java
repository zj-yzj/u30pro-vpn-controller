package com.codex.u30vpn.installer;

import java.io.ByteArrayInputStream;
import java.io.File;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.Arrays;

/** Host tests exercise package integrity, command boundaries and state transitions. */
public final class InstallerCoreTest {
    private static Class<?> core;
    private static int checks;

    public static void main(String[] args) throws Exception {
        try { core = Class.forName("com.codex.u30vpn.installer.InstallerCore"); }
        catch (ClassNotFoundException missing) { throw new AssertionError("InstallerCore package-integrity implementation is missing"); }
        integrity();
        commands();
        upgrade();
        rootAuthorization();
        results();
        transitions();
        System.out.println("InstallerCoreTest: " + checks + " checks passed");
    }

    private static Object call(String name, Class<?>[] types, Object... values) throws Exception {
        Method method = core.getDeclaredMethod(name, types);
        method.setAccessible(true);
        try { return method.invoke(null, values); }
        catch (InvocationTargetException wrapped) {
            Throwable cause = wrapped.getCause();
            if (cause instanceof Exception) throw (Exception) cause;
            throw wrapped;
        }
    }
    private static void check(boolean condition, String message) {
        checks++;
        if (!condition) throw new AssertionError(message);
    }
    private static File copy(byte[] data, File dir, String hash, long bytes) throws Exception {
        return (File) call("verifyAndCopy", new Class<?>[] {java.io.InputStream.class, File.class, String.class, long.class},
                new ByteArrayInputStream(data), dir, hash, bytes);
    }
    private static void rejects(byte[] bytes, File dir, String hash, long count) throws Exception {
        try { copy(bytes, dir, hash, count); throw new AssertionError("Bad asset was accepted"); }
        catch (java.io.IOException expected) { checks++; }
    }
    private static void integrity() throws Exception {
        File dir = Files.createTempDirectory("u30-installer-test-").toFile();
        byte[] abc = "abc".getBytes(StandardCharsets.UTF_8);
        String sha = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad";
        try {
            File asset = copy(abc, dir, sha, 3);
            check(Arrays.equals(abc, Files.readAllBytes(asset.toPath())), "Verified bytes were not published");
            rejects("abd".getBytes(StandardCharsets.UTF_8), dir, sha, 3);
            rejects("ab".getBytes(StandardCharsets.UTF_8), dir, sha, 3);
            rejects("abcd".getBytes(StandardCharsets.UTF_8), dir, sha, 3);
            check(Arrays.equals(abc, Files.readAllBytes(asset.toPath())), "A failed copy replaced the prior asset");
            check(dir.list().length == 1, "Failed extraction left temporary files");
        } finally {
            for (File file : dir.listFiles()) Files.delete(file.toPath());
            Files.delete(dir.toPath());
        }
    }
    private static String text(String name, String input) throws Exception {
        return (String) call(name, new Class<?>[] {String.class}, input);
    }
    private static boolean flag(String name, String input) throws Exception {
        return (Boolean) call(name, new Class<?>[] {String.class}, input);
    }
    private static void commands() throws Exception {
        String preflight = (String) call("preflightCommand", new Class<?>[] {});
        check(preflight.contains("/data/adb/modules/codex_u30pro_vpn") && preflight.contains("/data/adb/modules_update/codex_u30pro_vpn"), "Both module namespaces must be checked before Magisk overwrites staging");
        check(!preflight.contains("rm ") && !preflight.contains("mkdir "), "Preflight must be read only");
        check("'/data/user/0/a b/module.zip'".equals(text("shellQuote", "/data/user/0/a b/module.zip")), "Spaces escaped incorrectly");
        check("'a'\\''; reboot; #'".equals(text("shellQuote", "a'; reboot; #")), "A quote can escape the shell argument");
        check("magisk --install-module '/data/user/0/a/module.zip'".equals(text("installCommand", "/data/user/0/a/module.zip")), "Installer command changed or path became shell code");
        try { text("installCommand", "../module.zip"); throw new AssertionError("Relative module path accepted"); }
        catch (IllegalArgumentException expected) { checks++; }
        try { text("shellQuote", "bad\u0000path"); throw new AssertionError("NUL shell argument accepted"); }
        catch (IllegalArgumentException expected) { checks++; }
        check(flag("supportedVersion", "28100\n"), "Minimum supported Magisk rejected");
        check(!flag("supportedVersion", "28099"), "Old Magisk accepted");
        check(!flag("supportedVersion", "28100; reboot"), "Non-numeric version accepted");
        check(flag("supportsInstall", "Options:\n   --install-module ZIP      install a module zip file\n"), "Official CLI help rejected");
        check(!flag("supportsInstall", "not --install-module ZIP"), "Unrelated help text accepted");
    }
    private static void rootAuthorization() throws Exception {
        try { core.getDeclaredMethod("rootGranted", int.class, String.class, boolean.class, boolean.class); }
        catch (NoSuchMethodException missing) { throw new AssertionError("Root authorization policy is missing"); }
        Class<?>[] types = {int.class, String.class, boolean.class, boolean.class};
        check((Boolean) call("rootGranted", types, 0, "0\n", false, false), "Authorized root rejected");
        check(!(Boolean) call("rootGranted", types, 1, "0\n", false, false), "Denied su accepted due to output");
        check(!(Boolean) call("rootGranted", types, 0, "2000\n", false, false), "Non-root shell accepted");
        check(!(Boolean) call("rootGranted", types, 0, "0\n", true, false), "Uncertain authorization accepted");
        check(!(Boolean) call("rootGranted", types, 0, "0\n", false, true), "Truncated authorization accepted");
    }
    private static void upgrade() {
        String hash = "current-module";
        check(InstallerCore.restoredPhase(false, true, 4, 5, null, hash) == InstallerCore.Phase.READY,
                "A rebooted 1.3.0 installer blocked the new APK");
        check(InstallerCore.restoredPhase(false, true, 4, 4, null, hash) == InstallerCore.Phase.STAGED,
                "An unbooted legacy stage allowed replacement");
        check(InstallerCore.restoredPhase(false, true, 4, -1, null, hash) == InstallerCore.Phase.STAGED,
                "Unknown boot count admitted an upgrade");
        check(InstallerCore.restoredPhase(false, true, 4, 5, hash, hash) == InstallerCore.Phase.REVIEW,
                "The installed release did not keep its review state");
        check(InstallerCore.restoredPhase(true, true, 4, 5, null, hash) == InstallerCore.Phase.UNKNOWN,
                "A pending transaction must survive an APK update");
        check(InstallerCore.restoredPhase(false, false, -1, -1, null, hash) == InstallerCore.Phase.READY,
                "No history should allow preflight");

        String cmd = InstallerCore.preflightCommand();
        check(cmd.contains("$live/update") && cmd.contains("$live/remove") && cmd.contains("$live/disable")
                && cmd.contains("! -L") && cmd.contains("sha256sum manifest.json module.prop"),
                "Missing upgrade guards before Magisk clears the staging directory");
        String published = "0769e6e6f4a14814766523471db872a395502f0fdaa3ef8c6ca38163ac7b46fb  manifest.json\n"
                + "5440c6c67ebd3d847bee128195ee92d232212b4eae444bdd4920abc06bd6c9b0  module.prop\n";
        check(InstallerCore.classifySource(0, published, false, false) == InstallerCore.Source.V130,
                "Official 1.3.0 metadata not accepted");
        check(InstallerCore.classifySource(0, published.replace("  ", " *"), false, false) == InstallerCore.Source.V130,
                "Binary-mode sha256sum output not accepted");
        check(InstallerCore.classifySource(0, "U30PRO_PREFLIGHT_FRESH\n", false, false) == InstallerCore.Source.FRESH,
                "Fresh source not accepted");
        check(InstallerCore.classifySource(0, published.replace("5440", "0000"), false, false)
                == InstallerCore.Source.UNSUPPORTED, "Altered properties accepted");
        check(InstallerCore.classifySource(0, published.replace("0769", "0000"), false, false)
                == InstallerCore.Source.UNSUPPORTED, "Altered manifest accepted");
        check(InstallerCore.classifySource(0, published + "unexpected\n", false, false)
                == InstallerCore.Source.UNKNOWN, "Ambiguous result accepted");
        check(InstallerCore.classifySource(42, published, false, false) == InstallerCore.Source.CONFLICT,
                "Pending action ignored");
        check(InstallerCore.classifySource(43, published, false, false) == InstallerCore.Source.UNSUPPORTED,
                "Unsafe source ignored");
        check(InstallerCore.classifySource(0, published, false, true) == InstallerCore.Source.UNKNOWN,
                "Partial metadata accepted");
        check(InstallerCore.classifySource(0, published, true, false) == InstallerCore.Source.UNKNOWN,
                "Preflight timeout ignored");

        for (String code : new String[]{"upgrade_vpn_active", "upgrade_data_invalid", "upgrade_source_invalid",
                "upgrade_backup_exists", "busy", "existing_installation", "offline_core_invalid", "insufficient_space"}) {
            String message = InstallerCore.failureSummary("private-data\n{\"error\":{\"code\":\"" + code + "\"}}");
            check(!message.equals(InstallerCore.failureSummary("")) && !message.contains("private-data"),
                    "Missing or unsafe fixed message for " + code);
        }
        check(InstallerCore.failureSummary("private-data").equals(InstallerCore.failureSummary("")),
                "Unrecognized output leaked into user message");
    }
    private static String result(int exit, String output, boolean timeout, boolean overflow) throws Exception {
        return call("classifyInstall", new Class<?>[] {int.class, String.class, boolean.class, boolean.class}, exit, output, timeout, overflow).toString();
    }
    private static void results() throws Exception {
        check("STAGED".equals(result(0, "- prepare\nU30PRO_MODULE_STAGED\n- Done\n", false, false)), "Verified stage marker was ignored");
        check("ERROR".equals(result(1, "U30PRO_MODULE_STAGED\n", false, false)), "Nonzero install exit was accepted");
        check("UNKNOWN".equals(result(0, "- Done\n", false, false)), "Missing project marker was called successful");
        check("UNKNOWN".equals(result(0, "prefix U30PRO_MODULE_STAGED\n", false, false)), "Non-line marker was accepted");
        check("UNKNOWN".equals(result(0, "U30PRO_MODULE_STAGED\n", true, false)), "Timeout was called staged or rolled back");
        check("UNKNOWN".equals(result(0, "U30PRO_MODULE_STAGED\n", false, true)), "Truncated log was treated as complete evidence");
    }
    private static void transitions() throws Exception {
        Class<?> type = Class.forName("com.codex.u30vpn.installer.InstallerCore$Session");
        Object session = type.getDeclaredConstructor().newInstance();
        Method begin = type.getDeclaredMethod("beginInstall");
        Method finish = type.getDeclaredMethod("finish", Class.forName("com.codex.u30vpn.installer.InstallerCore$Phase"));
        Method reboot = type.getDeclaredMethod("beginReboot");
        Class<?> phases = Class.forName("com.codex.u30vpn.installer.InstallerCore$Phase");
        Object staged = phases.getField("STAGED").get(null);
        Object unknown = phases.getField("UNKNOWN").get(null);
        check(!(Boolean) reboot.invoke(session), "Reboot permitted before stage");
        check((Boolean) begin.invoke(session), "First install was not admitted");
        check(!(Boolean) begin.invoke(session), "Concurrent install was admitted");
        finish.invoke(session, staged);
        check(!(Boolean) begin.invoke(session), "Staged install was repeated");
        check((Boolean) reboot.invoke(session), "Explicit reboot rejected after stage");
        check(!(Boolean) reboot.invoke(session), "Duplicate reboot was admitted");
        finish.invoke(session, unknown);
        check(!(Boolean) begin.invoke(session), "Unknown root outcome admitted another install");
        check(!(Boolean) reboot.invoke(session), "Unknown outcome enabled reboot");
    }
}
