package com.auroramediaserver.app;

import android.animation.ObjectAnimator;
import android.animation.ValueAnimator;
import android.app.Activity;
import android.app.AlertDialog;
import android.app.UiModeManager;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.os.Build;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.ServiceWorkerClient;
import android.webkit.ServiceWorkerController;
import android.webkit.WebResourceResponse;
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

import java.io.IOException;
import java.net.HttpURLConnection;
import java.net.URL;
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
    private long lastKeyAt;             // when the remote (or keyboard) was last used
    private WebView intro;              // the opening animation, while it plays
    private boolean splashWanted;       // the app is ready for its start screen to go
    private int introKey = -1;          // the key that skipped the animation: its release is not passed on
    private Screens screens;            // the app's own copy of Aurora's screens (menus, home, settings)
    private volatile boolean ownScreens; // the page showing now is the app's copy
    private volatile String userAgent = "";
    private boolean unreachable;        // the form shows "can't reach the server"
    /** The oldest web engine the interface runs on (its copy for older TV browsers needs Chrome 53). */
    static final int MIN_WEBVIEW = 53;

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
        compactOnShortScreens(card);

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
        // "Watch this channel": am start ... --el live <channel id>
        final long live = intent == null ? 0 : intent.getLongExtra("live", 0);
        if (play > 0 || live > 0) { // when the app has only just started, as soon as it is connected
            pendingPlay = play;
            pendingLive = live;
            runPending();
        }
    }

    private long pendingPlay, pendingLive;

    private void runPending() {
        if (state != CONNECTED || web == null) return;
        if (pendingPlay > 0) web.evaluateJavascript("play(" + pendingPlay + ")", null);
        if (pendingLive > 0) web.evaluateJavascript("playLive(" + pendingLive + ")", null);
        pendingPlay = pendingLive = 0;
    }

    /**
     * A TV screen is only about 540 dp tall: with less room around it, the whole sign-in form
     * fits on one screen, so nothing scrolls out of sight while moving through it with a remote.
     */
    private void compactOnShortScreens(View card) {
        float dp = getResources().getDisplayMetrics().density;
        if (getResources().getDisplayMetrics().heightPixels / dp >= 600) return;
        View around = (View) card.getParent();
        int a = (int) (8 * dp), c = (int) (18 * dp);
        around.setPadding(a, a, a, a);
        card.setPadding(c, c, c, c);
        ViewGroup.MarginLayoutParams v = (ViewGroup.MarginLayoutParams) findViewById(R.id.version).getLayoutParams();
        v.topMargin = (int) (8 * dp);
        ViewGroup.MarginLayoutParams g = (ViewGroup.MarginLayoutParams) goBtn.getLayoutParams();
        g.topMargin = (int) (12 * dp);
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
        startIntro();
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

    /**
     * The opening animation: the robot that writes Aurora with a laser, with its sounds, from the
     * app's own copy, so it plays each time the app opens whatever version the server runs. Any
     * button or a tap skips it. The app menu (and My preferences, Playback, in the app) can make it
     * play only after the app updates, or never, and turn its sounds off. Automated tests start the
     * app with --ez intro false.
     */
    private void startIntro() {
        String mode = prefs.getString("intro", "always");
        if (!getIntent().getBooleanExtra("intro", true) || "off".equals(mode)) return;
        if ("update".equals(mode) && Updater.installedVersion(this).equals(prefs.getString("introSeen", ""))) return;
        intro = findViewById(R.id.intro);
        WebSettings s = intro.getSettings();
        s.setJavaScriptEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false); // its sounds play without a tap first
        if (isTv()) s.setUserAgentString(s.getUserAgentString() + " AuroraTV"); // "press any button", not "tap"
        intro.setBackgroundColor(0xFF07080C);
        intro.addJavascriptInterface(new IntroBridge(), "AuroraIntro");
        intro.setVisibility(View.VISIBLE);
        intro.loadUrl("file:///android_asset/intro.html");
        prefs.edit().putString("introSeen", Updater.installedVersion(this)).apply();
        root.postDelayed(this::endIntro, 15000); // never longer than this, whatever happens
    }

    /** The animation finished, or was skipped: the start screen goes once the app is ready. */
    private void endIntro() {
        if (intro == null) return;
        final WebView v = intro;
        intro = null;
        v.animate().alpha(0f).setDuration(350).withEndAction(() -> {
            v.setVisibility(View.GONE);
            v.destroy(); // and its sounds stop
        }).start();
        if (splashWanted) {
            splashGoing = false;
            hideSplash();
        }
        if (state == IDLE) focusForm();
    }

    private class IntroBridge {
        @JavascriptInterface
        public boolean sound() {
            return prefs.getBoolean("introSound", true);
        }

        @JavascriptInterface
        public void done() {
            runOnUiThread(MainActivity.this::endIntro);
        }
    }

    /** Fades the splash out once the first screen is ready, after it has been seen for a moment. */
    private void hideSplash() {
        splashWanted = true;
        if (intro != null) return; // the robot finishes first (or a button skips it)
        if (splash == null || splashGoing) return;
        splashGoing = true;
        long shown = splashAt == 0 ? 0 : SystemClock.uptimeMillis() - splashAt; // 0: not drawn yet
        splash.postDelayed(() -> {
            quietServerIntro();
            splash.animate().alpha(0f).setDuration(400).withEndAction(() -> {
                splash.setVisibility(View.GONE);
                if (splashRun != null) splashRun.cancel();
            }).start();
        }, Math.max(0, 1700 - shown));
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

    private final Runnable watchdog = () -> {
        if (state != CONNECTING) return;
        web.stopLoading();
        notReached(base + " is not answering.");
    };

    /** Tries the server again by itself while the "can't reach" message shows and nobody is using the remote. */
    private final Runnable retry = () -> {
        if (state != IDLE || !unreachable || isFinishing()) return;
        if (SystemClock.uptimeMillis() - lastKeyAt < 8000 || prefs.getString("base", "").isEmpty()) {
            scheduleRetry();
            return;
        }
        base = prefs.getString("base", "");
        pendingUser = pendingPass = "";
        startLoading();
    };

    private void scheduleRetry() {
        root.removeCallbacks(retry);
        if (!prefs.getString("base", "").isEmpty()) root.postDelayed(retry, 10000);
    }

    private void notReached(String why) {
        showForm(why + " Check that Aurora is running on the PC and that this device is on the same network (or that remote access is on)."
                + (prefs.getString("base", "").isEmpty() ? "" : " Trying again every few seconds."));
        unreachable = true;
        scheduleRetry();
    }

    private void startLoading() {
        if (webTooOld()) return;
        state = CONNECTING;
        unreachable = false;
        root.removeCallbacks(retry);
        root.removeCallbacks(watchdog);
        root.postDelayed(watchdog, 25000);
        errorBox.setVisibility(View.GONE);
        busy.setVisibility(View.VISIBLE);
        goBtn.setEnabled(false);
        goBtn.setText("Connecting…");
        web.loadUrl(base + "/");
    }

    private void showForm(String error) {
        state = IDLE;
        unreachable = false;
        root.removeCallbacks(watchdog);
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
        if (intro == null) focusForm(); // while the robot plays, no keyboard over it: the form gets focus after
    }

    private void focusForm() {
        if (serverBox.getText().length() == 0) serverBox.requestFocus();
        else if (userBox.getText().length() == 0) userBox.requestFocus();
        else passBox.requestFocus();
    }

    private void showLibrary() {
        state = CONNECTED;
        root.removeCallbacks(watchdog);
        hideSplash();
        passBox.setText("");
        pendingPass = "";
        prefs.edit().putString("base", base).apply();
        connect.setVisibility(View.GONE);
        web.setVisibility(View.VISIBLE);
        web.requestFocus();
        CookieManager.getInstance().flush();
    }

    /**
     * The app plays the opening animation itself: the server's page shows only the logo. A server
     * from 1.0.29 on sees AuroraIntro in the app's user agent; 1.0.27 and 1.0.28 would play it
     * again, so their animation is skipped as a key press would.
     */
    private void quietServerIntro() {
        if (web != null) web.evaluateJavascript("(function(){var s=window.auroraSplash;if(s&&s.full&&!s.ended)"
                + "document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}))})()", null);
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
        ws.setUserAgentString(ws.getUserAgentString() + " AuroraAndroid/" + Updater.installedVersion(this) + " AuroraIntro/1" + (isTv() ? " AuroraTV" : ""));
        ws.setTextZoom(100); // a TV's large-text setting would break the page's layout; it is made for TVs already
        CookieManager.getInstance().setAcceptCookie(true);
        web.setBackgroundColor(0xFF07080C);
        web.addJavascriptInterface(new Bridge(), "AuroraApp");
        userAgent = ws.getUserAgentString();
        if (screens == null) screens = new Screens(this);
        Pins.install(this); // the app's own look at the server's page trusts what the person trusted
        if (Build.VERSION.SDK_INT >= 24) {
            // a page an older Aurora installed for working offline fetches through here
            ServiceWorkerController.getInstance().setServiceWorkerClient(new ServiceWorkerClient() {
                @Override
                public WebResourceResponse shouldInterceptRequest(WebResourceRequest req) {
                    return intercept(req, true);
                }
            });
        }
        // Test builds let the automated tests look inside the page (Chrome's remote debugging).
        if ((getApplicationInfo().flags & android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE) != 0) WebView.setWebContentsDebuggingEnabled(true);

        web.setWebViewClient(new WebViewClient() {
            @Override
            public WebResourceResponse shouldInterceptRequest(WebView view, WebResourceRequest req) {
                return intercept(req, false);
            }

            @Override
            public void onPageStarted(WebView view, String url, Bitmap favicon) {
                pageFailed = false;
                pageUrl = url == null ? "" : url;
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                pageUrl = url == null ? "" : url;
                quietServerIntro();
                // signs in only on the server's own page: never on a page somewhere else
                if (state == CONNECTING && !pageFailed && onServer()) signIn();
                else if (state == CONNECTED && !pageFailed && onServer()) runPending();
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest req, WebResourceError err) {
                if (!req.isForMainFrame()) return;
                pageFailed = true;
                if (state == CONNECTING || state == CONNECTED) notReached("Can't reach " + base + ".");
            }

            /** Android 5.1 calls only this one (the other comes with Android 6). */
            @Override
            @SuppressWarnings("deprecation")
            public void onReceivedError(WebView view, int code, String description, String failingUrl) {
                if (Build.VERSION.SDK_INT >= 23) return; // the other one has told already
                pageFailed = true;
                if (state == CONNECTING || state == CONNECTED) notReached("Can't reach " + base + ".");
            }

            @Override
            @android.annotation.TargetApi(26)
            public boolean onRenderProcessGone(WebView view, RenderProcessGoneDetail detail) {
                // Low-memory TVs can lose the page's engine; Android would close the whole app.
                restartWebView();
                return true;
            }

            @Override
            public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
                checkCertificate(handler, error);
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest req) {
                return req.isForMainFrame() && elsewhere(req.getUrl());
            }

            /** Android 5.1 and 6 call only this one: links to other sites must leave the app there too. */
            @Override
            @SuppressWarnings("deprecation")
            public boolean shouldOverrideUrlLoading(WebView view, String url) {
                return Build.VERSION.SDK_INT < 24 && elsewhere(Uri.parse(url));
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
    private volatile String pageUrl = ""; // the page now showing, as the web view last said

    /** Whether the page showing is the server's own: the bridge's actions are for its page only. */
    private boolean onServer() {
        return !base.isEmpty() && !pageUrl.isEmpty() && sameSite(Uri.parse(pageUrl));
    }

    /**
     * A link to another site opens in the browser, never inside the app (where the page would
     * reach the app's bridge). Only web addresses are handed on: no intent: or other schemes.
     * Returns whether the web view must not load it itself.
     */
    private boolean elsewhere(Uri u) {
        if (sameSite(u)) return false;
        String scheme = u.getScheme() == null ? "" : u.getScheme().toLowerCase(java.util.Locale.ROOT);
        if (!scheme.equals("http") && !scheme.equals("https")) return true; // not followed at all
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, u));
        } catch (ActivityNotFoundException e) { // many TVs have no web browser
            new AlertDialog.Builder(MainActivity.this).setTitle("Open this on a phone or computer")
                    .setMessage(u.toString()).setPositiveButton("OK", null).show();
        } catch (Exception ignored) {
        }
        return true;
    }

    /**
     * The app's own screens: Aurora's page, its scripts, styles, fonts and icons come from the
     * app (assets/ui, made by scripts/app-ui.py), so the menus, home screen and settings change
     * when the app updates, whatever the server's version. The films, pictures, settings and
     * progress still come from the server. Runs off the main thread.
     */
    private WebResourceResponse intercept(WebResourceRequest req, boolean worker) {
        if (screens == null || base.isEmpty() || !"GET".equals(req.getMethod())) return null;
        Uri u = req.getUrl();
        if (!sameSite(u)) return null;
        String path = u.getPath() == null || u.getPath().isEmpty() ? "/" : u.getPath();
        if ("/".equals(path) || "/index.html".equals(path)) return worker || req.isForMainFrame() ? page(u) : null;
        return ownScreens ? screens.serve(path) : null;
    }

    /**
     * The page: the server's, read here first for its version. A server the app's screens work
     * with (1.0.27 on) gets the app's copy; an older one, or "the server's screens" chosen in the
     * app menu, keeps its own. Not reached (or a certificate not trusted yet): the web view tries
     * itself, and says what went wrong as before.
     */
    private WebResourceResponse page(Uri u) {
        ownScreens = false;
        if ("server".equals(prefs.getString("screens", "app"))) return null;
        HttpURLConnection c = null;
        try {
            c = (HttpURLConnection) new URL(u.toString()).openConnection();
            c.setInstanceFollowRedirects(false); // another site's page must never be shown as the server's
            c.setConnectTimeout(6000);
            c.setReadTimeout(10000);
            c.setRequestProperty("User-Agent", userAgent);
            if (c.getResponseCode() != 200) return null;
            String theirs = Screens.read(c.getInputStream());
            String tag = Screens.htmlTag(theirs);
            if (screens.fits(Screens.versionOf(tag))) {
                WebResourceResponse mine = screens.page(tag);
                if (mine != null) {
                    ownScreens = true;
                    return mine;
                }
            }
            return Screens.html(theirs);
        } catch (IOException | RuntimeException e) {
            return null;
        } finally {
            if (c != null) c.disconnect();
        }
    }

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
                + "if(!u||!p){const m=await fetch('/api/me');if(m.ok)return 'open';if(!p)return 'needlogin';}"
                + "const r=await fetch('/api/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:u,password:p})});"
                + "if(r.ok)return 'signedin';if(r.status===429)return 'locked';return 'bad';"
                + "}catch(e){return 'notaurora';}})().then(r=>AuroraApp.result(r));";
        web.evaluateJavascript(js, null);
    }

    private class Bridge {
        /** The web interface hands videos to the built-in player, which plays far more formats. */
        @JavascriptInterface
        public void play(final String id, final double start) {
            if (!onServer()) return;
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
            if (!onServer()) return;
            runOnUiThread(() -> {
                try {
                    startActivity(new Intent(MainActivity.this, LiveActivity.class)
                            .putExtra("base", base).putExtra("id", Long.parseLong(id)).putExtra("query", query == null ? "" : query));
                } catch (NumberFormatException ignored) {
                }
            });
        }

        /** More free TV: which of the free apps are on this device, and which store it has. */
        @JavascriptInterface
        public String freeApps() {
            return FreeTv.state(MainActivity.this);
        }

        /** Opens a free app: "ok", or "missing" when it is not installed. */
        @JavascriptInterface
        public String openFreeApp(final String id) {
            if (!onServer()) return "missing";
            return FreeTv.open(MainActivity.this, id);
        }

        /** Opens a free app's page in the store, to install it: "ok", or "nostore". */
        @JavascriptInterface
        public String getFreeApp(final String id) {
            if (!onServer()) return "nostore";
            return FreeTv.get(MainActivity.this, id);
        }

        /** My preferences, Playback, changed inside the app: the app's own start screen follows it. */
        @JavascriptInterface
        public void setIntro(final String mode, final boolean sound) {
            if (onServer() && "always".equals(mode) || "update".equals(mode) || "off".equals(mode))
                prefs.edit().putString("intro", mode).putBoolean("introSound", sound).apply();
        }

        @JavascriptInterface
        public void result(final String r) {
            if (r == null || !onServer()) return;
            runOnUiThread(() -> {
                if (state != CONNECTING) return;
                switch (r) {
                    case "signedin":
                        showLibrary();
                        web.reload();
                        break;
                    case "open":
                        showLibrary();
                        runPending();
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
        // Only the person's own server may be trusted this way. A poster or a trailer from
        // another site with a bad certificate (a TV with a wrong clock, a network that inspects
        // traffic) is simply not shown: no question, and nobody is signed out.
        if (base.isEmpty() || !sameSite(u)) {
            handler.cancel();
            return;
        }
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
            appMenu();
        }
    }

    private void appMenu() {
        {
            AlertDialog menu = new AlertDialog.Builder(this)
                    .setTitle("Aurora")
                    .setItems(new String[]{"Change server or user", "Check for app update",
                            "off".equals(prefs.getString("intro", "always")) ? "Opening animation: off (turn on)" : "Opening animation: on (turn off)",
                            prefs.getBoolean("introSound", true) ? "Its sounds: on (turn off)" : "Its sounds: off (turn on)",
                            "server".equals(prefs.getString("screens", "app")) ? "Screens: the server's (use the app's)" : "Screens: the app's (use the server's)", "Exit"}, (d, which) -> {
                        if (which == 0) {
                            prefs.edit().remove("base").apply();
                            web.loadUrl("about:blank");
                            showForm(null);
                        } else if (which == 1) {
                            updater.checkNow();
                        } else if (which == 2) {
                            prefs.edit().putString("intro", "off".equals(prefs.getString("intro", "always")) ? "always" : "off").apply();
                        } else if (which == 3) {
                            prefs.edit().putBoolean("introSound", !prefs.getBoolean("introSound", true)).apply();
                        } else if (which == 4) {
                            // the app's own menus and screens, or the server's (should an update of one not suit the other)
                            prefs.edit().putString("screens", "server".equals(prefs.getString("screens", "app")) ? "app" : "server").apply();
                            web.reload();
                        } else {
                            finish();
                        }
                    })
                    .show();
            menu.getListView().requestFocus(); // so OK works straight away with a remote
            menu.getListView().setSelection(0);
        }
    }

    @Override
    public boolean dispatchKeyEvent(KeyEvent e) {
        if (intro != null && e.getAction() == KeyEvent.ACTION_DOWN) {
            introKey = e.getKeyCode();
            endIntro();
            return true;
        }
        if (introKey == e.getKeyCode() && e.getAction() == KeyEvent.ACTION_UP) {
            introKey = -1;
            return true;
        }
        if (e.getAction() == KeyEvent.ACTION_DOWN) {
            lastKeyAt = SystemClock.uptimeMillis();
            if (e.getKeyCode() == KeyEvent.KEYCODE_MENU && state == CONNECTED && e.getRepeatCount() == 0) {
                appMenu();
                return true;
            }
        }
        return super.dispatchKeyEvent(e);
    }

    /** A TV: Android TV, Google TV or Fire TV. The page then sets itself up for a remote. */
    private boolean isTv() {
        UiModeManager ui = (UiModeManager) getSystemService(UI_MODE_SERVICE);
        return (ui != null && ui.getCurrentModeType() == Configuration.UI_MODE_TYPE_TELEVISION)
                || getPackageManager().hasSystemFeature(PackageManager.FEATURE_LEANBACK)
                || getPackageManager().hasSystemFeature("amazon.hardware.fire_tv");
    }

    /** The version of the system's web engine, from its own description (0 if unknown). */
    private int webViewVersion() {
        try {
            java.util.regex.Matcher m = java.util.regex.Pattern.compile("Chrome/(\\d+)").matcher(WebSettings.getDefaultUserAgent(this));
            return m.find() ? Integer.parseInt(m.group(1)) : 0;
        } catch (Exception e) {
            return 0;
        }
    }

    /** An engine too old for the interface: say what to update instead of trying. */
    private boolean webTooOld() {
        int v = webViewVersion();
        if (v == 0 || v >= MIN_WEBVIEW) return false;
        showForm("This device's web engine (Chrome " + v + ") is too old for Aurora. "
                + (getPackageManager().hasSystemFeature("amazon.hardware.fire_tv")
                ? "Install the latest system update: Settings, My Fire TV, About, Check for updates."
                : "Update “Android System WebView” in the Play Store, or install the latest system update."));
        return true;
    }

    /** Starts the page's engine again after it stopped, and reopens Aurora where it was. */
    private void restartWebView() {
        ViewGroup parent = (ViewGroup) web.getParent();
        int at = parent.indexOfChild(web);
        ViewGroup.LayoutParams lp = web.getLayoutParams();
        int vis = web.getVisibility();
        parent.removeView(web);
        web.destroy();
        web = new WebView(this);
        web.setId(R.id.web);
        web.setVisibility(vis);
        parent.addView(web, at, lp);
        setUpWebView();
        if (!base.isEmpty() && state != IDLE) {
            pendingUser = pendingPass = "";
            startLoading();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (state == CONNECTED && web != null) web.evaluateJavascript("window.auroraNativeDone&&auroraNativeDone()", null);   // refresh progress after the player closes
        if (updater != null) updater.resume(); // back from allowing updates in Android's settings
    }

    @Override
    protected void onPause() {
        super.onPause();
        if (intro != null) endIntro(); // leaving the app: the animation and its sounds stop
        CookieManager.getInstance().flush();
    }
}
