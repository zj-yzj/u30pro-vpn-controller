package com.codex.u30vpn;

import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.SecureRandom;
import java.security.spec.MGF1ParameterSpec;
import java.util.Base64;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import javax.crypto.Cipher;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.OAEPParameterSpec;
import javax.crypto.spec.PSource;
import javax.crypto.spec.SecretKeySpec;

/** Host-only: exercises real JCA crypto, independent of Android stubs. */
public final class CryptoEnvelopeTest {
    private static final byte[] LABEL = "u30pro-vpn-web-v1".getBytes(StandardCharsets.US_ASCII);

    public static void main(String[] args) throws Exception {
        KeyPairGenerator generator = KeyPairGenerator.getInstance("RSA");
        generator.initialize(2048, new SecureRandom());
        KeyPair pair = generator.generateKeyPair();
        String pem = "-----BEGIN PUBLIC KEY-----\n"
                + Base64.getMimeEncoder(64, new byte[]{'\n'}).encodeToString(pair.getPublic().getEncoded())
                + "\n-----END PUBLIC KEY-----\n";
        String plain = "{\"v\":1,\"issuedAt\":1800000000000,\"nonce\":\"AAAAAAAAAAAAAAAAAAAAAA\","
                + "\"action\":\"select\",\"id\":\"n-0123456789abcdef\"}";
        String first = CryptoEnvelope.seal(pem, plain);
        String second = CryptoEnvelope.seal(pem, plain);
        check(!first.equals(second), "encryption must use fresh key and IV");
        String envelope = new String(Base64.getUrlDecoder().decode(first), StandardCharsets.UTF_8);
        check(envelope.startsWith("{\"v\":1,"), "versioned JSON envelope");
        byte[] wrapped = field(envelope, "key");
        byte[] iv = field(envelope, "iv");
        byte[] data = field(envelope, "data");
        check(wrapped.length == 256 && iv.length == 12, "RSA2048 and GCM IV sizes");
        Cipher rsa = Cipher.getInstance("RSA/ECB/OAEPPadding");
        rsa.init(Cipher.DECRYPT_MODE, pair.getPrivate(), new OAEPParameterSpec(
                "SHA-256", "MGF1", MGF1ParameterSpec.SHA256, new PSource.PSpecified(LABEL)));
        byte[] key = rsa.doFinal(wrapped);
        check(key.length == 32, "AES256 key");
        Cipher aes = Cipher.getInstance("AES/GCM/NoPadding");
        aes.init(Cipher.DECRYPT_MODE, new SecretKeySpec(key, "AES"), new GCMParameterSpec(128, iv));
        aes.updateAAD(LABEL);
        check(plain.equals(new String(aes.doFinal(data), StandardCharsets.UTF_8)), "plaintext roundtrip");
        data[data.length - 1] ^= 1;
        boolean rejected = false;
        try {
            aes.init(Cipher.DECRYPT_MODE, new SecretKeySpec(key, "AES"), new GCMParameterSpec(128, iv));
            aes.updateAAD(LABEL);
            aes.doFinal(data);
        } catch (GeneralSecurityException expected) { rejected = true; }
        check(rejected, "tampered GCM tag must be rejected");
        rejected = false;
        try { CryptoEnvelope.seal("not a public key", plain); }
        catch (GeneralSecurityException | IllegalArgumentException expected) { rejected = true; }
        check(rejected, "invalid key must not be accepted");

        // v2.0 envelope builder tests (16-byte rawurl base64 ends with canonical 2-bit char: A/Q/g/w)
        String nonce = CryptoEnvelope.newNonce();
        check(nonce.matches("[A-Za-z0-9_-]{22}"), "newNonce must emit 16-byte rawurl base64");
        String setModePlain = CryptoEnvelope.buildSetModePlaintext(1800000000000L, nonce, "global", true);
        check(("{\"v\":1,\"issuedAt\":1800000000000,\"nonce\":\"" + nonce + "\",\"action\":\"set-mode\",\"mode\":\"global\",\"closeDirect\":true}").equals(setModePlain),
                "set-mode plaintext mismatch");
        String wifiNonce = CryptoEnvelope.newNonce();
        String setWifiPlain = CryptoEnvelope.buildSetWifiApPlaintext(1800000000000L, wifiNonce, false);
        check(("{\"v\":1,\"issuedAt\":1800000000000,\"nonce\":\"" + wifiNonce + "\",\"action\":\"set-wifi-ap\",\"enabled\":false}").equals(setWifiPlain),
                "set-wifi-ap plaintext mismatch");
        String healthNonce = CryptoEnvelope.newNonce();
        String checkHealthPlain = CryptoEnvelope.buildCheckHealthPlaintext(1800000000000L, healthNonce);
        check(("{\"v\":1,\"issuedAt\":1800000000000,\"nonce\":\"" + healthNonce + "\",\"action\":\"check-health\"}").equals(checkHealthPlain),
                "check-health plaintext mismatch");
        String uplinkNonce = CryptoEnvelope.newNonce();
        String setUplinkPlain = CryptoEnvelope.buildSetUplinkPlaintext(1800000000000L, uplinkNonce, "wifi_sta", false);
        check(("{\"v\":1,\"issuedAt\":1800000000000,\"nonce\":\"" + uplinkNonce + "\",\"action\":\"set-uplink\",\"uplink\":\"wifi_sta\",\"restoreAp\":false}").equals(setUplinkPlain),
                "set-uplink plaintext mismatch");
        rejected = false;
        try { CryptoEnvelope.buildSetModePlaintext(1800000000000L, nonce, "direct", false); }
        catch (GeneralSecurityException expected) { rejected = true; }
        check(rejected, "invalid routing mode must be rejected");
        rejected = false;
        try { CryptoEnvelope.buildSetUplinkPlaintext(1800000000000L, uplinkNonce, "eth0", false); }
        catch (GeneralSecurityException expected) { rejected = true; }
        check(rejected, "invalid uplink must be rejected");

        String setModeEnv = CryptoEnvelope.seal(pem, setModePlain);
        String setWifiEnv = CryptoEnvelope.seal(pem, setWifiPlain);
        String checkHealthEnv = CryptoEnvelope.seal(pem, checkHealthPlain);
        String setUplinkEnv = CryptoEnvelope.seal(pem, setUplinkPlain);

        if (args.length == 1 && args[0].equals("--fixture")) {
            System.out.println("{\"privateKeyPkcs8\":\""
                    + Base64.getEncoder().encodeToString(pair.getPrivate().getEncoded())
                    + "\",\"envelope\":\"" + first
                    + "\",\"setModeEnvelope\":\"" + setModeEnv
                    + "\",\"setWifiApEnvelope\":\"" + setWifiEnv
                    + "\",\"checkHealthEnvelope\":\"" + checkHealthEnv
                    + "\",\"setUplinkEnvelope\":\"" + setUplinkEnv + "\"}");
        } else {
            System.out.println("CRYPTO_ENVELOPE_TEST_OK: RSA-OAEP-SHA256/MGF1-SHA256 label, AES256-GCM AAD, v2 builders, randomization, tamper rejection");
        }
    }

    private static byte[] field(String json, String name) {
        Matcher matcher = Pattern.compile("\\\"" + name + "\\\":\\\"([A-Za-z0-9+/=]+)\\\"").matcher(json);
        if (!matcher.find()) throw new AssertionError("missing field: " + name);
        return Base64.getDecoder().decode(matcher.group(1));
    }

    private static void check(boolean valid, String message) {
        if (!valid) throw new AssertionError(message);
    }
}
