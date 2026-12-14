package com.auroramediaserver.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.app.PendingIntent;
import android.app.ProgressDialog;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInstaller;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.widget.Toast;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/**
 * Keeps the app up to date from the project's GitHub releases, like the server's own updater:
 * finds the newest release, downloads its APK and hands it to Android to install. Android only
 * accepts it if it is signed with the same key as the installed app.
 */
class Updater {
    static final String ACTION_INSTALL_STATUS = "com.auroramediaserver.app.INSTALL_STATUS";
    private static final String LATEST = "https://api.github.com/repos/johnny4091-allstar/Aurora-Media-server/releases/latest";
    private static final String ASSET = "Aurora-android.apk";
    private static final long CHECK_EVERY_MS = 12L * 60 * 60 * 1000;

    private final Activity act;
    private final SharedPreferences prefs;

    Updater(Activity act) {
        this.act = act;
        this.prefs = act.getSharedPreferences("aurora", Activity.MODE_PRIVATE);
    }

    static String installedVersion(Activity a) {
        try {
            return a.getPackageManager().getPackageInfo(a.getPackageName(), 0).versionName;
        } catch (Exception e) {
            return "0.0.0";
        }
    }

    /** Compares dotted versions: positive when a is newer than b. */
    static int compare(String a, String b) {
        String[] x = a.replaceFirst("^v", "").split("\\."), y = b.replaceFirst("^v", "").split("\\.");
        for (int i = 0; i < Math.max(x.length, y.length); i++) {
            int p = i < x.length ? num(x[i]) : 0, q = i < y.length ? num(y[i]) : 0;
            if (p != q) return p - q;
        }
        return 0;
    }

    private static int num(String s) {
        try {
            return Integer.parseInt(s.replaceAll("\\D.*$", ""));
        } catch (Exception e) {
            return 0;
        }
    }

    /** Quiet check at start-up, at most twice a day. Development builds (0.0.0) never update. */
    void checkInBackground() {
        if (installedVersion(act).equals("0.0.0")) return;
        if (System.currentTimeMillis() - prefs.getLong("update_checked", 0) < CHECK_EVERY_MS) return;
        check(false);
    }

    /** Check asked for by the person: always answers, even with "you are up to date". */
    void checkNow() {
        check(true);
    }

    private void check(final boolean loud) {
        new Thread(() -> {
            try {
                JSONObject rel = new JSONObject(new String(fetch(LATEST), "UTF-8"));
                final String tag = rel.getString("tag_name");
                String url = null;
                JSONArray assets = rel.optJSONArray("assets");
                for (int i = 0; assets != null && i < assets.length(); i++) {
                    JSONObject a = assets.getJSONObject(i);
                    if (ASSET.equals(a.optString("name"))) url = a.getString("browser_download_url");
                }
                prefs.edit().putLong("update_checked", System.currentTimeMillis()).apply();
                final String apk = url;
                final boolean newer = apk != null && compare(tag, installedVersion(act)) > 0;
                act.runOnUiThread(() -> {
                    if (act.isFinishing()) return;
                    if (newer) offer(tag, apk);
                    else if (loud) toast("Aurora is up to date (" + installedVersion(act) + ").");
                });
            } catch (Exception e) {
                if (loud) act.runOnUiThread(() -> toast("Could not check for updates: " + e.getMessage()));
            }
        }).start();
    }

    private void offer(final String tag, final String url) {
        new AlertDialog.Builder(act)
                .setTitle("Update available")
                .setMessage("Aurora " + tag + " is available. You have " + installedVersion(act) + ".")
                .setPositiveButton("Update", (d, w) -> download(url))
                .setNegativeButton("Later", null)
                .show();
    }

    private void download(final String url) {
        if (Build.VERSION.SDK_INT >= 26 && !act.getPackageManager().canRequestPackageInstalls()) {
            // Android asks once for permission to install updates from this app.
            new AlertDialog.Builder(act)
                    .setTitle("Allow updates")
                    .setMessage("Android needs your permission for Aurora to install its own updates. Turn on “Allow from this source” on the next screen, come back, and choose Update again.")
                    .setPositiveButton("Open settings", (d, w) -> {
                        try {
                            act.startActivity(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + act.getPackageName())));
                        } catch (Exception e) {
                            act.startActivity(new Intent(Settings.ACTION_SECURITY_SETTINGS));
                        }
                        prefs.edit().putLong("update_checked", 0).apply(); // offer again on return
                    })
                    .setNegativeButton("Cancel", null)
                    .show();
            return;
        }
        final ProgressDialog pd = new ProgressDialog(act);
        pd.setMessage("Downloading update…");
        pd.setProgressStyle(ProgressDialog.STYLE_HORIZONTAL);
        pd.setMax(100);
        pd.setCancelable(false);
        pd.show();
        new Thread(() -> {
            try {
                File out = new File(act.getCacheDir(), "update.apk");
                HttpURLConnection c = (HttpURLConnection) new URL(url).openConnection();
                c.setConnectTimeout(20000);
                c.setReadTimeout(30000);
                c.setInstanceFollowRedirects(true);
                if (c.getResponseCode() != 200) throw new Exception("download failed (" + c.getResponseCode() + ")");
                long total = c.getContentLength(), done = 0;
                try (InputStream in = c.getInputStream(); OutputStream os = new FileOutputStream(out)) {
                    byte[] buf = new byte[65536];
                    for (int n; (n = in.read(buf)) > 0; ) {
                        os.write(buf, 0, n);
                        done += n;
                        if (total > 0) pd.setProgress((int) (done * 100 / total));
                    }
                }
                install(out);
                act.runOnUiThread(pd::dismiss);
            } catch (Exception e) {
                act.runOnUiThread(() -> {
                    pd.dismiss();
                    toast("Update failed: " + e.getMessage());
                });
            }
        }).start();
    }

    /** Hands the APK to Android's installer. The result comes back through onInstallStatus. */
    private void install(File apk) throws Exception {
        PackageInstaller pi = act.getPackageManager().getPackageInstaller();
        PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
        params.setAppPackageName(act.getPackageName());
        if (Build.VERSION.SDK_INT >= 31) {
            // After the first update Android lets the app update itself without another prompt.
            params.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED);
        }
        int id = pi.createSession(params);
        try (PackageInstaller.Session session = pi.openSession(id)) {
            try (InputStream in = new FileInputStream(apk); OutputStream os = session.openWrite("aurora", 0, apk.length())) {
                byte[] buf = new byte[65536];
                for (int n; (n = in.read(buf)) > 0; ) os.write(buf, 0, n);
                session.fsync(os);
            }
            Intent back = new Intent(act, MainActivity.class).setAction(ACTION_INSTALL_STATUS);
            int flags = PendingIntent.FLAG_UPDATE_CURRENT | (Build.VERSION.SDK_INT >= 31 ? PendingIntent.FLAG_MUTABLE : 0);
            session.commit(PendingIntent.getActivity(act, 1, back, flags).getIntentSender());
        }
    }

    void onInstallStatus(Intent intent) {
        int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            Intent confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
            if (confirm != null) act.startActivity(confirm); // Android's own "Update this app?" screen
        } else if (status == PackageInstaller.STATUS_SUCCESS) {
            toast("Aurora was updated.");
        } else if (status != PackageInstaller.STATUS_FAILURE_ABORTED) {
            String msg = intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE);
            toast("Update could not be installed" + (msg == null ? "." : ": " + msg));
        }
    }

    private void toast(String s) {
        Toast.makeText(act, s, Toast.LENGTH_LONG).show();
    }

    private static byte[] fetch(String url) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(url).openConnection();
        c.setConnectTimeout(15000);
        c.setReadTimeout(15000);
        c.setRequestProperty("Accept", "application/vnd.github+json");
        c.setRequestProperty("User-Agent", "AuroraAndroid");
        if (c.getResponseCode() != 200) throw new Exception("server answered " + c.getResponseCode());
        try (InputStream in = c.getInputStream()) {
            ByteArrayOutputStream bo = new ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            for (int n; (n = in.read(buf)) > 0; ) bo.write(buf, 0, n);
            return bo.toByteArray();
        }
    }
}
