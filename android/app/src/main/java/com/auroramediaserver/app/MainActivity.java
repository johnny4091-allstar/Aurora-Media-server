package com.auroramediaserver.app;

import android.animation.ObjectAnimator;
import android.animation.ValueAnimator;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Bitmap;
import android.net.Uri;
import android.net.http.SslCertificate;
import android.net.http.SslError;
import android.os.Bundle;
import android.os.SystemClock;
import android.util.Base64;
import android.view.KeyEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowManager;
import android.view.animation.AccelerateDecelerateInterpolator;
import android.view.animation.DecelerateInterpolator;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputMethodManager;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.SslErrorHandler;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.TextView;

import org.json.JSONObject;

import java.security.MessageDigest;

/**
 * The whole app: a connect screen (server address, then username and password underneath)
 * and a full-screen view of the Aurora server's own interface. Works with touch on phones
 * and with a remote control on Android TV.
 */
public class MainActivity extends Activity {
    private static final int IDLE = 0, CONNECTING = 1, CONNECTED = 2;

    private SharedPreferences prefs;
    private WebView web;
    private View connect, busy;
    private EditText serverBox, userBox, passBox;
    private TextView errorBox;
    private Button goBtn;
    private FrameLayout root;

    private int state = IDLE;
    private String base = "";          // e.g. http://192.168.1.50:2026
    private String pendingUser = "", pendingPass = "";
    private View fullscreenView;
    private WebChromeClient.CustomViewCallback fullscreenCallback;
    private Updater updater;
    private View splash;
    private ObjectAnimator splashRun;
    private long splashAt;
    private boolean splashGoing;

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        setContentView(R.layout.main);
        prefs = getSharedPreferences("aurora", MODE_PRIVATE);
        root = findViewById(R.id.root);
        web = findViewById(R.id.web);
        connect = findViewById(R.id.connect);
        busy = findViewById(R.id.busy);
        serverBox = findViewById(R.id.server);
        userBox = findViewById(R.id.user);
        passBox = findViewById(R.id.pass);
        errorBox = findViewById(R.id.error);
        goBtn = findViewById(R.id.go);
        // The sign-in card is at most 440 dp wide and always leaves a margin, so it also looks right on tablets and TVs.
        View card = findViewById(R.id.card);
        int cardWidth = Math.min((int) (440 * getResources().getDisplayMetrics().density), getResources().getDisplayMetrics().widthPixels - (int) (32 * getResources().getDisplayMetrics().density));
        card.getLayoutParams().width = cardWidth;
        ((TextView) findViewById(R.id.version)).setText("Aurora for Android " + Updater.installedVersion(this));

        // Keep the form a comfortable width on tablets and TVs.
        View form = (View) serverBox.getParent();
        float dp = getResources().getDisplayMetrics().density;
        int max = (int) (440 * dp);
        if (getResources().getDisplayMetrics().widthPixels - (int) (48 * dp) > max) {
            ViewGroup.LayoutParams lp = form.getLayoutParams();
            lp.width = max;
            form.setLayoutParams(lp);
        }

        startSplash();
        setUpWebView();
        goBtn.setOnClickListener(v -> connectFromForm());
        passBox.setOnEditorActionListener((v, action, ev) -> {
            if (action == EditorInfo.IME_ACTION_GO || action == EditorInfo.IME_ACTION_DONE
                    || (ev != null && ev.getKeyCode() == KeyEvent.KEYCODE_ENTER && ev.getAction() == KeyEvent.ACTION_DOWN)) {
                connectFromForm();
                return true;
            }
            return false;
        });

        serverBox.setText(prefs.getString("server_typed", ""));
        userBox.setText(prefs.getString("user", ""));
        String savedBase = prefs.getString("base", "");
        if (!savedBase.isEmpty()) {
            // Already signed in before: go straight to the library. The session cookie is
            // kept by the system; if it has expired the server shows its own sign-in page.
            base = savedBase;
            pendingUser = pendingPass = "";
            startLoading();
        } else {
            showForm(null);
        }

        updater = new Updater(this);
        updater.checkInBackground();
        handleIntent(getIntent());
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        handleIntent(intent);
    }

    /**
     * Whether a link points at the Aurora server itself. A text comparison would also let in
     * "http://host:2026@elsewhere" or "http://host:20260.elsewhere", and pages there must
     * never get the app's bridge.
     */
    private boolean sameSite(Uri u) {
        Uri b = Uri.parse(base);
        return u.getScheme() != null && u.getScheme().equalsIgnoreCase(b.getScheme())
                && u.getHost() != null && u.getHost().equalsIgnoreCase(b.getHost())
                && u.getUserInfo() == null && portOf(u) == portOf(b);
    }

    private static int portOf(Uri u) {
        int p = u.getPort();
        return p != -1 ? p : "https".equalsIgnoreCase(u.getScheme()) ? 443 : 80;
    }

    private void handleIntent(Intent intent) {
        if (intent != null && Updater.ACTION_INSTALL_STATUS.equals(intent.getAction())) {
            updater.onInstallStatus(intent);
        }
        // "Play this item" from a launcher shortcut or another app: am start ... --el play <id>
        final long play = intent == null ? 0 : intent.getLongExtra("play", 0);
        if (play > 0 && state == CONNECTED) web.evaluateJavascript("play(" + play + ")", null);
        // "Watch this channel": am start ... --el live <channel id>
        final long live = intent == null ? 0 : intent.getLongExtra("live", 0);
        if (live > 0 && state == CONNECTED) web.evaluateJavascript("playLive(" + live + ")", null);
    }

    // ---- splash ----

    /**
     * The wordmark fades in on the dark background, with a thin light running underneath.
     * Everything starts when the splash is first drawn: on a slow device getting the app ready
     * takes a while, and that time must not eat into the time the splash is seen.
     */
    private void startSplash() {
        splash = findViewById(R.id.splash);
        final float dp = getResources().getDisplayMetrics().density;
        final View word = findViewById(R.id.splash_word);
        word.getLayoutParams().width = Math.min((int) (360 * dp), (int) (getResources().getDisplayMetrics().widthPixels * 0.72f));
        word.setAlpha(0f);
        word.setScaleX(0.965f);
        word.setScaleY(0.965f);
        final View bar = findViewById(R.id.splash_bar);
        bar.setAlpha(0f);
        splash.post(() -> { // runs once the first frame is on screen
            splashAt = SystemClock.uptimeMillis();
            word.animate().alpha(1f).scaleX(1f).scaleY(1f).setDuration(900).setInterpolator(new DecelerateInterpolator(2f)).start();
            bar.animate().alpha(1f).setStartDelay(600).setDuration(400).start();
            splashRun = ObjectAnimator.ofFloat(findViewById(R.id.splash_run), "translationX", -53 * dp, 132 * dp);
            splashRun.setDuration(1200);
            splashRun.setRepeatCount(ValueAnimator.INFINITE);
            splashRun.setInterpolator(new AccelerateDecelerateInterpolator());
            splashRun.start();
            splash.postDelayed(this::hideSplash, 9000); // never longer than this, whatever happens
        });
    }

    /** Fades the splash out once the first screen is ready, after it has been seen for a moment. */
    private void hideSplash() {
        if (splash == null || splashGoing) return;
        splashGoing = true;
        long shown = splashAt == 0 ? 0 : SystemClock.uptimeMillis() - splashAt; // 0: not drawn yet
        splash.postDelayed(() -> splash.animate().alpha(0f).setDuration(400).withEndAction(() -> {
            splash.setVisibility(View.GONE);
            if (splashRun != null) splashRun.cancel();
        }).start(), Math.max(0, 1700 - shown));
    }

    // ---- connect screen ----

    /** Turns what a person types into a full address. "192.168.1.50" becomes http://192.168.1.50:2026. */
    static String normalizeAddress(String typed) {
        String s = typed.trim();
        while (s.endsWith("/")) s = s.substring(0, s.length() - 1);
        if (s.isEmpty()) return "";
        String scheme = "";
        int i = s.indexOf("://");
        if (i > 0) {
            scheme = s.substring(0, i).toLowerCase();
            s = s.substring(i + 3);
        }
        int slash = s.indexOf('/');
        if (slash >= 0) s = s.substring(0, slash);
        if (s.isEmpty() || s.contains(" ")) return "";
        String host = s, port = "";
        int colon = s.lastIndexOf(':');
        if (colon > 0 && s.indexOf(':') == colon) { // one colon: host:port (not a bare IPv6 address)
            host = s.substring(0, colon);
            port = s.substring(colon + 1);
            if (!port.matches("\\d{1,5}")) return "";
        }
        if (scheme.isEmpty()) scheme = port.equals("2027") || port.equals("443") ? "https" : "http";
        if (!scheme.equals("http") && !scheme.equals("https")) return "";
        if (port.isEmpty()) port = scheme.equals("https") ? "2027" : "2026";
        return scheme + "://" + host + ":" + port;
    }

    private void connectFromForm() {
        String typed = serverBox.getText().toString();
        String addr = normalizeAddress(typed);
        if (addr.isEmpty()) {
            showForm("Type your server's address, for example 192.168.1.50");
            serverBox.requestFocus();
            return;
        }
        hideKeyboard();
        base = addr;
        pendingUser = userBox.getText().toString().trim();
        pendingPass = passBox.getText().toString();
        prefs.edit().putString("server_typed", typed.trim()).putString("user", pendingUser).apply();
        startLoading();
    }

    private void startLoading() {
        state = CONNECTING;
        errorBox.setVisibility(View.GONE);
        busy.setVisibility(View.VISIBLE);
        goBtn.setEnabled(false);
        goBtn.setText("Connecting…");
        web.loadUrl(base + "/");
    }

    private void showForm(String error) {
        state = IDLE;
        hideSplash();
        web.setVisibility(View.INVISIBLE);
        web.stopLoading();
        connect.setVisibility(View.VISIBLE);
        busy.setVisibility(View.GONE);
        goBtn.setEnabled(true);
        goBtn.setText("Connect");
        if (error == null) {
            errorBox.setVisibility(View.GONE);
        } else {
            errorBox.setText(error);
            errorBox.setVisibility(View.VISIBLE);
        }
        if (serverBox.getText().length() == 0) serverBox.requestFocus();
        else if (userBox.getText().length() == 0) userBox.requestFocus();
        else passBox.requestFocus();
    }

    private void showLibrary() {
        state = CONNECTED;
        hideSplash();
        passBox.setText("");
        pendingPass = "";
        prefs.edit().putString("base", base).apply();
        connect.setVisibility(View.GONE);
        web.setVisibility(View.VISIBLE);
        web.requestFocus();
        CookieManager.getInstance().flush();
    }

    private void hideKeyboard() {
        InputMethodManager imm = (InputMethodManager) getSystemService(Context.INPUT_METHOD_SERVICE);
        if (imm != null) imm.hideSoftInputFromWindow(root.getWindowToken(), 0);
    }

    // ---- the server's interface ----

    private void setUpWebView() {
        WebSettings ws = web.getSettings();
        ws.setJavaScriptEnabled(true);
        ws.setDomStorageEnabled(true);
        ws.setMediaPlaybackRequiresUserGesture(false);
        ws.setUserAgentString(ws.getUserAgentString() + " AuroraAndroid/" + Updater.installedVersion(this));
        CookieManager.getInstance().setAcceptCookie(true);
        web.setBackgroundColor(0xFF07080C);
        web.addJavascriptInterface(new Bridge(), "AuroraApp");
        // Test builds let the automated tests look inside the page (Chrome's remote debugging).
        if ((getApplicationInfo().flags & android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE) != 0) WebView.setWebContentsDebuggingEnabled(true);

        web.setWebViewClient(new WebViewClient() {
            @Override
            public void onPageStarted(WebView view, String url, Bitmap favicon) {
                pageFailed = false;
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                if (state == CONNECTING && !pageFailed) signIn();
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest req, WebResourceError err) {
                if (!req.isForMainFrame()) return;
                pageFailed = true;
                if (state == CONNECTING || state == CONNECTED) {
                    showForm("Can't reach " + base + ". Check the address, that Aurora is running on the PC, and that this device is on the same network (or that remote access is on).");
                }
            }

            @Override
            public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
                checkCertificate(handler, error);
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest req) {
                Uri u = req.getUrl();
                if (req.isForMainFrame() && !sameSite(u)) { // links to other sites open in the browser
                    try {
                        startActivity(new Intent(Intent.ACTION_VIEW, u));
                    } catch (Exception ignored) {
                    }
                    return true;
                }
                return false;
            }
        });

        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public void onShowCustomView(View view, CustomViewCallback callback) { // full-screen video
                if (fullscreenView != null) {
                    callback.onCustomViewHidden();
                    return;
                }
                fullscreenView = view;
                fullscreenCallback = callback;
                root.addView(view, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
                getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
                getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY);
            }

            @Override
            public void onHideCustomView() {
                exitFullscreen();
            }
        });
    }

    private boolean pageFailed;

    private void exitFullscreen() {
        if (fullscreenView == null) return;
        root.removeView(fullscreenView);
        fullscreenView = null;
        getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_VISIBLE);
        if (fullscreenCallback != null) fullscreenCallback.onCustomViewHidden();
        fullscreenCallback = null;
    }

    /**
     * Runs inside the freshly loaded page: checks it really is an Aurora server, then signs in
     * with what was typed. Doing it in the page means the session cookie lands exactly where
     * the server's interface expects it.
     */
    private void signIn() {
        String js = "(async()=>{try{"
                + "const s=await fetch('/api/status');const j=await s.json();"
                + "if(!j||!j.version)return 'notaurora';"
                + "if(j.needsSetup)return 'open';"
                + "const u=" + JSONObject.quote(pendingUser) + ",p=" + JSONObject.quote(pendingPass) + ";"
                + "if(!u){const m=await fetch('/api/me');return m.ok?'open':'needlogin';}"
                + "const r=await fetch('/api/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:u,password:p})});"
                + "if(r.ok)return 'signedin';if(r.status===429)return 'locked';return 'bad';"
                + "}catch(e){return 'notaurora';}})().then(r=>AuroraApp.result(r));";
        web.evaluateJavascript(js, null);
    }

    private class Bridge {
        /** The web interface hands videos to the built-in player, which plays far more formats. */
        @JavascriptInterface
        public void play(final String id, final double start) {
            runOnUiThread(() -> {
                try {
                    startActivity(new Intent(MainActivity.this, PlayerActivity.class)
                            .putExtra("base", base).putExtra("id", Long.parseLong(id)).putExtra("start", start));
                } catch (NumberFormatException ignored) {
                }
            });
        }

        /** Live TV channels play in the built-in player too. query is the channel filter in use, for channel up/down. */
        @JavascriptInterface
        public void live(final String id, final String query) {
            runOnUiThread(() -> {
                try {
                    startActivity(new Intent(MainActivity.this, LiveActivity.class)
                            .putExtra("base", base).putExtra("id", Long.parseLong(id)).putExtra("query", query == null ? "" : query));
                } catch (NumberFormatException ignored) {
                }
            });
        }

        @JavascriptInterface
        public void result(final String r) {
            runOnUiThread(() -> {
                if (state != CONNECTING) return;
                switch (r) {
                    case "signedin":
                        showLibrary();
                        web.reload();
                        break;
                    case "open":
                        showLibrary();
                        break;
                    case "needlogin":
                        showForm(prefs.getString("base", "").isEmpty() ? "Enter your Aurora username and password." : "Please sign in again.");
                        break;
                    case "bad":
                        passBox.setText("");
                        showForm("Wrong username or password.");
                        break;
                    case "locked":
                        showForm("Too many wrong passwords. Try again in 15 minutes.");
                        break;
                    default:
                        showForm("Something answered at " + base + ", but it is not an Aurora server. Check the address.");
                }
            });
        }
    }

    // ---- self-made certificates (remote access uses https with the server's own certificate) ----

    /**
     * Aurora servers make their own certificate, which no phone trusts by default. The first
     * time, ask the person; after that, accept only that exact certificate for that server, so
     * an impostor with a different certificate is refused.
     */
    private void checkCertificate(final SslErrorHandler handler, SslError error) {
        final String print = fingerprint(error.getCertificate());
        Uri u = Uri.parse(error.getUrl());
        final String key = "cert:" + u.getHost() + ":" + u.getPort();
        String known = prefs.getString(key, "");
        if (print.isEmpty()) {
            handler.cancel();
            return;
        }
        if (known.equals(print)) {
            handler.proceed();
            return;
        }
        boolean changed = !known.isEmpty();
        new AlertDialog.Builder(this)
                .setTitle(changed ? "This server's certificate has changed" : "Trust this server?")
                .setMessage((changed
                        ? "The security certificate of " + u.getHost() + " is different from the one you trusted before. That happens if Aurora was reinstalled, but it can also mean someone is impersonating your server."
                        : u.getHost() + " uses a security certificate it made itself, which is normal for an Aurora server. The connection is encrypted. Only continue if this is your server.")
                        + "\n\nFingerprint: " + print.substring(0, 23) + "…")
                .setCancelable(false)
                .setPositiveButton(changed ? "Trust the new one" : "Trust", (d, w) -> {
                    prefs.edit().putString(key, print).apply();
                    handler.proceed();
                })
                .setNegativeButton("Cancel", (d, w) -> {
                    handler.cancel();
                    showForm("Not connected: the server's certificate was not trusted.");
                })
                .show();
    }

    private static String fingerprint(SslCertificate cert) {
        try {
            byte[] der = SslCertificate.saveState(cert).getByteArray("x509-certificate");
            byte[] h = MessageDigest.getInstance("SHA-256").digest(der);
            StringBuilder sb = new StringBuilder();
            for (byte b : h) sb.append(String.format("%02X:", b));
            return sb.substring(0, sb.length() - 1);
        } catch (Exception e) {
            return "";
        }
    }

    // ---- back button / remote control ----

    @Override
    public void onBackPressed() {
        if (fullscreenView != null) {
            exitFullscreen();
        } else if (state == CONNECTED) {
            // The page first: an open menu or dialog, or the keyboard, closes before Back leaves the page.
            web.evaluateJavascript("(window.auroraBack&&auroraBack())?'yes':''", v -> {
                if (!"\"yes\"".equals(v)) pageBack();
            });
        } else {
            super.onBackPressed();
        }
    }

    private void pageBack() {
        if (state == CONNECTED && web.canGoBack()) {
            web.goBack();
        } else if (state == CONNECTED) {
            new AlertDialog.Builder(this)
                    .setTitle("Aurora")
                    .setItems(new String[]{"Change server or user", "Check for app update", "Exit"}, (d, which) -> {
                        if (which == 0) {
                            prefs.edit().remove("base").apply();
                            web.loadUrl("about:blank");
                            showForm(null);
                        } else if (which == 1) {
                            updater.checkNow();
                        } else {
                            finish();
                        }
                    })
                    .show();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (state == CONNECTED && web != null) web.evaluateJavascript("window.auroraNativeDone&&auroraNativeDone()", null);   // refresh progress after the player closes
    }

    @Override
    protected void onPause() {
        super.onPause();
        CookieManager.getInstance().flush();
    }
}
