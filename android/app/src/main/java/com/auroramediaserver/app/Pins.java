package com.auroramediaserver.app;

import android.content.Context;
import android.content.SharedPreferences;

import java.security.KeyStore;
import java.security.MessageDigest;
import java.security.cert.CertificateException;
import java.security.cert.X509Certificate;
import java.util.Map;

import javax.net.ssl.HostnameVerifier;
import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.TrustManager;
import javax.net.ssl.TrustManagerFactory;
import javax.net.ssl.X509TrustManager;

/**
 * Lets the app's own connections (the video player) reach an Aurora server whose self-made
 * certificate the person already chose to trust in the sign-in screen. Everything else is
 * still checked the normal way, and a trusted Aurora certificate is only accepted for the
 * server address it was trusted for.
 */
final class Pins {
    private static boolean installed;
    /** The certificate the handshake on this thread accepted only as a trusted Aurora one (else null). */
    private static final ThreadLocal<String> pinned = new ThreadLocal<>();

    private Pins() {
    }

    static String fingerprint(byte[] der) {
        try {
            byte[] h = MessageDigest.getInstance("SHA-256").digest(der);
            StringBuilder sb = new StringBuilder();
            for (byte b : h) sb.append(String.format("%02X:", b));
            return sb.substring(0, sb.length() - 1);
        } catch (Exception e) {
            return "";
        }
    }

    /** True when this exact certificate was trusted for this host (any port). */
    static boolean trustedFor(Map<String, ?> prefs, String host, String print) {
        if (print.isEmpty()) return false;
        for (Map.Entry<String, ?> e : prefs.entrySet()) {
            String k = e.getKey();
            if (k.startsWith("cert:" + host + ":") && print.equals(e.getValue())) return true;
        }
        return false;
    }

    static boolean trustedAnywhere(Map<String, ?> prefs, String print) {
        if (print.isEmpty()) return false;
        for (Map.Entry<String, ?> e : prefs.entrySet()) {
            if (e.getKey().startsWith("cert:") && print.equals(e.getValue())) return true;
        }
        return false;
    }

    static synchronized void install(Context ctx) {
        if (installed) return;
        try {
            final SharedPreferences prefs = ctx.getApplicationContext().getSharedPreferences("aurora", Context.MODE_PRIVATE);
            TrustManagerFactory f = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm());
            f.init((KeyStore) null);
            X509TrustManager found = null;
            for (TrustManager t : f.getTrustManagers()) if (t instanceof X509TrustManager) found = (X509TrustManager) t;
            final X509TrustManager system = found;
            X509TrustManager tm = new X509TrustManager() {
                @Override
                public void checkClientTrusted(X509Certificate[] chain, String authType) throws CertificateException {
                    system.checkClientTrusted(chain, authType);
                }

                @Override
                public void checkServerTrusted(X509Certificate[] chain, String authType) throws CertificateException {
                    pinned.set(null);
                    try {
                        system.checkServerTrusted(chain, authType);
                    } catch (CertificateException e) {
                        String print = chain == null || chain.length == 0 ? "" : fingerprint(chain[0].getEncoded());
                        if (!trustedAnywhere(prefs.getAll(), print)) throw e;
                        pinned.set(print); // accepted only as a trusted Aurora certificate: the host is checked next
                    }
                }

                @Override
                public X509Certificate[] getAcceptedIssuers() {
                    return system.getAcceptedIssuers();
                }
            };
            SSLContext sc = SSLContext.getInstance("TLS");
            sc.init(null, new TrustManager[]{tm}, null);
            final HostnameVerifier normal = HttpsURLConnection.getDefaultHostnameVerifier();
            HttpsURLConnection.setDefaultSSLSocketFactory(sc.getSocketFactory());
            HttpsURLConnection.setDefaultHostnameVerifier((host, session) -> {
                // A certificate the system does not trust, accepted above only because the person
                // trusted it for their server: only for that server's address. Otherwise one
                // trusted for any server would also pass for any name it carries (GitHub's, say,
                // where updates come from).
                String print = pinned.get();
                pinned.set(null);
                try {
                    String got = fingerprint(session.getPeerCertificates()[0].getEncoded());
                    if (print != null && print.equals(got)) return trustedFor(prefs.getAll(), host, got);
                    if (normal.verify(host, session)) return true;
                    return trustedFor(prefs.getAll(), host, got);
                } catch (Exception e) {
                    return false;
                }
            });
            installed = true;
        } catch (Exception ignored) {
            // without this, https servers with self-made certificates simply fail to play
        }
    }
}
