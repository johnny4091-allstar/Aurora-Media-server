package com.auroramediaserver.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.TextUtils;
import android.util.Log;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.webkit.CookieManager;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import androidx.media3.common.AudioAttributes;
import androidx.media3.common.C;
import androidx.media3.common.MediaItem;
import androidx.media3.common.MimeTypes;
import androidx.media3.common.PlaybackException;
import androidx.media3.common.Player;
import androidx.media3.datasource.DefaultHttpDataSource;
import androidx.media3.exoplayer.DefaultRenderersFactory;
import androidx.media3.exoplayer.ExoPlayer;
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory;
import androidx.media3.ui.PlayerView;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.text.DateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Plays a live TV channel with the device's own player. A remote's up/down (or channel) keys
 * change channel, and people who are allowed to can record what they are watching.
 */
public class LiveActivity extends Activity {
    static final String TAG = "AuroraLive";

    /** One channel, as much as the player shows of it. */
    static class Channel {
        long id;
        String name = "", number = "", group = "", nowTitle = "", nowDesc = "";
        long nowStart, nowStop;

        static Channel from(JSONObject o) {
            Channel c = new Channel();
            c.id = o.optLong("id");
            c.name = o.optString("name");
            c.number = o.optString("number");
            c.group = o.optString("group");
            JSONObject n = o.optJSONObject("now");
            if (n != null) {
                c.nowTitle = n.optString("title");
                c.nowDesc = n.optString("desc");
                c.nowStart = n.optLong("start");
                c.nowStop = n.optLong("stop");
            }
            return c;
        }
    }

    /** The channel that comes "step" places after the one with this id, wrapping round. -1 when there is nowhere to go. */
    static int stepIndex(long[] ids, long current, int step) {
        if (ids.length < 2) return -1;
        int at = -1;
        for (int i = 0; i < ids.length; i++) if (ids[i] == current) at = i;
        if (at < 0) return step > 0 ? 0 : ids.length - 1;
        return ((at + step) % ids.length + ids.length) % ids.length;
    }

    /** Choices offered by the record button, as {label, key}. key is "prog" or a number of minutes. */
    static List<String[]> recordChoices(String nowTitle, long nowStop, long nowSeconds, String until) {
        List<String[]> out = new ArrayList<>();
        if (nowTitle != null && !nowTitle.isEmpty() && nowStop > nowSeconds + 30) out.add(new String[]{nowTitle + " (until " + until + ")", "prog"});
        out.add(new String[]{"The next 30 minutes", "30"});
        out.add(new String[]{"The next hour", "60"});
        out.add(new String[]{"The next 2 hours", "120"});
        out.add(new String[]{"The next 3 hours", "180"});
        return out;
    }

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    private ExoPlayer player;
    private PlayerView view;
    private LinearLayout top, bottom, message;
    private TextView nameView, nowView, messageText;
    private ProgressBar spinner;
    private Button recButton, retryButton, nextButton;

    private String base, cookie, query, agent = "Aurora for Android";
    private final List<Channel> channels = new ArrayList<>();
    private Channel current = new Channel();
    private boolean closed, canRecord, started;
    private long recordingId, stoppedId;
    private String recordingTitle = "";
    private int retries;

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        Pins.install(this);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        base = getIntent().getStringExtra("base");
        query = getIntent().getStringExtra("query");
        if (query == null) query = "";
        current.id = getIntent().getLongExtra("id", 0);
        cookie = CookieManager.getInstance().getCookie(base);
        try {
            agent = "Aurora for Android " + getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
        } catch (Exception ignored) {
        }
        buildScreen();

        Map<String, String> headers = new HashMap<>();
        if (cookie != null) headers.put("Cookie", cookie);
        headers.put("X-Aurora-Client", agent);
        headers.put("X-Aurora-Device", PlayerActivity.deviceName());
        // The first request waits while the server tunes the channel, which can take a while.
        DefaultHttpDataSource.Factory http = new DefaultHttpDataSource.Factory().setUserAgent(agent)
                .setDefaultRequestProperties(headers).setAllowCrossProtocolRedirects(true)
                .setConnectTimeoutMs(15000).setReadTimeoutMs(60000);
        player = new ExoPlayer.Builder(this,
                new DefaultRenderersFactory(this)
                        .setExtensionRendererMode(DefaultRenderersFactory.EXTENSION_RENDERER_MODE_ON)
                        .setEnableDecoderFallback(true))
                .setMediaSourceFactory(new DefaultMediaSourceFactory(this).setDataSourceFactory(http))
                .build();
        player.setAudioAttributes(new AudioAttributes.Builder().setUsage(C.USAGE_MEDIA).setContentType(C.AUDIO_CONTENT_TYPE_MOVIE).build(), true);
        view.setPlayer(player);
        player.addListener(new Player.Listener() {
            @Override
            public void onPlaybackStateChanged(int state) {
                spinner.setVisibility(state == Player.STATE_BUFFERING && message.getVisibility() != View.VISIBLE ? View.VISIBLE : View.GONE);
                if (state == Player.STATE_READY && !started) {
                    started = true;
                    retries = 0;
                    wake();   // show what is on as the picture arrives
                    Log.i(TAG, "live playing channel=" + current.id + " video=" + player.getVideoFormat() + " audio=" + player.getAudioFormat());
                }
                if (state == Player.STATE_ENDED) problem("The channel stopped sending video. It may be off the air, or your provider may be busy.");
            }

            @Override
            public void onPlayerError(PlaybackException e) {
                if (e.errorCode == PlaybackException.ERROR_CODE_BEHIND_LIVE_WINDOW) {   // fell too far behind: jump back to live
                    player.seekToDefaultPosition();
                    player.prepare();
                    return;
                }
                Log.w(TAG, "live problem channel=" + current.id + " " + e.getErrorCodeName());
                explain();
            }
        });
        tune(current.id);
        loadChannels();
        ui.postDelayed(refresher, 60000);
    }

    // ---- screen ----

    private int dp(int v) {
        return (int) (v * getResources().getDisplayMetrics().density);
    }

    private Button button(String text) {
        Button b = new Button(this);
        b.setText(text);
        b.setAllCaps(false);
        b.setTextColor(Color.WHITE);
        b.setTextSize(16);
        b.setBackgroundResource(R.drawable.button_glass);
        b.setPadding(dp(18), dp(8), dp(18), dp(8));
        b.setFocusable(true);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(-2, -2);
        lp.setMargins(0, 0, dp(10), 0);
        b.setLayoutParams(lp);
        return b;
    }

    private void buildScreen() {
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.BLACK);
        view = new PlayerView(this);
        view.setUseController(false);
        view.setFocusable(false);
        root.addView(view, new FrameLayout.LayoutParams(-1, -1));

        spinner = new ProgressBar(this);
        root.addView(spinner, new FrameLayout.LayoutParams(dp(56), dp(56), Gravity.CENTER));

        top = new LinearLayout(this);
        top.setOrientation(LinearLayout.HORIZONTAL);
        top.setGravity(Gravity.CENTER_VERTICAL);
        top.setPadding(dp(22), dp(18), dp(22), dp(40));
        top.setBackground(new GradientDrawable(GradientDrawable.Orientation.TOP_BOTTOM, new int[]{0xCC000000, 0x00000000}));
        LinearLayout titles = new LinearLayout(this);
        titles.setOrientation(LinearLayout.VERTICAL);
        nameView = new TextView(this);
        nameView.setTextColor(Color.WHITE);
        nameView.setTextSize(20);
        nameView.setTypeface(Typeface.DEFAULT_BOLD);
        nameView.setSingleLine(true);
        nameView.setEllipsize(TextUtils.TruncateAt.END);
        nowView = new TextView(this);
        nowView.setTextColor(0xFFD0D3E0);
        nowView.setTextSize(15);
        nowView.setSingleLine(true);
        nowView.setEllipsize(TextUtils.TruncateAt.END);
        titles.addView(nameView);
        titles.addView(nowView);
        top.addView(titles, new LinearLayout.LayoutParams(0, -2, 1));
        TextView live = new TextView(this);
        live.setText("LIVE");
        live.setTextColor(Color.WHITE);
        live.setTextSize(12);
        live.setTypeface(Typeface.DEFAULT_BOLD);
        live.setPadding(dp(10), dp(4), dp(10), dp(4));
        GradientDrawable badge = new GradientDrawable();
        badge.setColor(0xFFE5304A);
        badge.setCornerRadius(dp(6));
        live.setBackground(badge);
        top.addView(live);
        root.addView(top, new FrameLayout.LayoutParams(-1, -2, Gravity.TOP));

        bottom = new LinearLayout(this);
        bottom.setOrientation(LinearLayout.HORIZONTAL);
        bottom.setGravity(Gravity.CENTER_VERTICAL);
        bottom.setPadding(dp(22), dp(40), dp(22), dp(18));
        bottom.setBackground(new GradientDrawable(GradientDrawable.Orientation.BOTTOM_TOP, new int[]{0xCC000000, 0x00000000}));
        Button prev = button("◀  Previous channel");
        nextButton = button("Next channel  ▶");
        recButton = button("●  Record");
        recButton.setVisibility(View.GONE);
        prev.setOnClickListener(v -> step(-1));
        nextButton.setOnClickListener(v -> step(1));
        recButton.setOnClickListener(v -> recordMenu());
        bottom.addView(prev);
        bottom.addView(nextButton);
        bottom.addView(recButton);
        root.addView(bottom, new FrameLayout.LayoutParams(-1, -2, Gravity.BOTTOM));

        message = new LinearLayout(this);
        message.setOrientation(LinearLayout.VERTICAL);
        message.setGravity(Gravity.CENTER);
        message.setPadding(dp(30), dp(30), dp(30), dp(30));
        message.setVisibility(View.GONE);
        TextView head = new TextView(this);
        head.setText("This channel is not playing");
        head.setTextColor(Color.WHITE);
        head.setTextSize(20);
        head.setTypeface(Typeface.DEFAULT_BOLD);
        head.setGravity(Gravity.CENTER);
        messageText = new TextView(this);
        messageText.setTextColor(0xFFD0D3E0);
        messageText.setTextSize(16);
        messageText.setGravity(Gravity.CENTER);
        messageText.setPadding(0, dp(8), 0, dp(18));
        LinearLayout row = new LinearLayout(this);
        row.setGravity(Gravity.CENTER);
        retryButton = button("Try again");
        Button back = button("Back to channels");
        retryButton.setOnClickListener(v -> tune(current.id));
        back.setOnClickListener(v -> finish());
        row.addView(retryButton);
        row.addView(back);
        message.addView(head);
        message.addView(messageText);
        message.addView(row);
        root.addView(message, new FrameLayout.LayoutParams(-1, -2, Gravity.CENTER));

        setContentView(root);
        root.setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
        wake();
    }

    private final Runnable hider = () -> {
        if (message.getVisibility() == View.VISIBLE) return;
        top.setVisibility(View.GONE);
        bottom.setVisibility(View.GONE);
    };

    private boolean overlayShown() {
        return bottom.getVisibility() == View.VISIBLE;
    }

    private void wake() {
        boolean was = overlayShown();
        top.setVisibility(View.VISIBLE);
        bottom.setVisibility(View.VISIBLE);
        if (!was && message.getVisibility() != View.VISIBLE) nextButton.requestFocus();
        ui.removeCallbacks(hider);
        ui.postDelayed(hider, 5000);
    }

    private void showTitles() {
        nameView.setText((current.number.isEmpty() ? "" : current.number + "   ") + current.name);
        long now = System.currentTimeMillis() / 1000;
        nowView.setText(!current.nowTitle.isEmpty() && current.nowStop > now ? current.nowTitle + " · until " + clock(current.nowStop) : current.group);
        recButton.setVisibility(canRecord ? View.VISIBLE : View.GONE);
        recButton.setText(recordingId > 0 ? "■  Stop recording" : "●  Record");
        recButton.setTextColor(recordingId > 0 ? 0xFFFF8F9A : Color.WHITE);
    }

    private String clock(long seconds) {
        return DateFormat.getTimeInstance(DateFormat.SHORT).format(new Date(seconds * 1000));
    }

    // ---- remote control ----

    @Override
    public boolean dispatchKeyEvent(KeyEvent e) {
        if (e.getAction() != KeyEvent.ACTION_DOWN) return super.dispatchKeyEvent(e);
        boolean shown = overlayShown(), failed = message.getVisibility() == View.VISIBLE;
        switch (e.getKeyCode()) {
            case KeyEvent.KEYCODE_CHANNEL_UP:
            case KeyEvent.KEYCODE_PAGE_UP:
                step(1);
                return true;
            case KeyEvent.KEYCODE_CHANNEL_DOWN:
            case KeyEvent.KEYCODE_PAGE_DOWN:
                step(-1);
                return true;
            case KeyEvent.KEYCODE_DPAD_UP:
                step(-1);
                return true;
            case KeyEvent.KEYCODE_DPAD_DOWN:
                step(1);
                return true;
            case KeyEvent.KEYCODE_MEDIA_RECORD:
                if (canRecord) recordMenu();
                return true;
            case KeyEvent.KEYCODE_MEDIA_PLAY_PAUSE:
            case KeyEvent.KEYCODE_MEDIA_PLAY:
            case KeyEvent.KEYCODE_MEDIA_PAUSE:
            case KeyEvent.KEYCODE_HEADSETHOOK:
                // used here, so they never start or stop music in another app; live TV pauses and carries on
                if (player != null) {
                    boolean play = e.getKeyCode() == KeyEvent.KEYCODE_MEDIA_PLAY || (e.getKeyCode() != KeyEvent.KEYCODE_MEDIA_PAUSE && !player.getPlayWhenReady());
                    player.setPlayWhenReady(play);
                    if (play) getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
                    else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
                    wake();
                }
                return true;
            case KeyEvent.KEYCODE_DPAD_CENTER:
            case KeyEvent.KEYCODE_ENTER:
            case KeyEvent.KEYCODE_DPAD_LEFT:
            case KeyEvent.KEYCODE_DPAD_RIGHT:
                if (!shown && !failed) {   // the first press only brings the buttons back
                    wake();
                    return true;
                }
                wake();
                return super.dispatchKeyEvent(e);
            default:
                return super.dispatchKeyEvent(e);
        }
    }

    @Override
    public boolean dispatchTouchEvent(MotionEvent e) {
        if (e.getAction() == MotionEvent.ACTION_DOWN) {
            if (!overlayShown()) {
                wake();
                return true;
            }
            wake();
        }
        return super.dispatchTouchEvent(e);
    }

    // ---- talking to the server ----

    /** Returns {status code, body}. Unlike a plain request, an error answer is kept so its message can be shown. */
    private String[] call(String method, String path, String body) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(base + path).openConnection();
        c.setConnectTimeout(15000);
        c.setReadTimeout(60000);
        c.setRequestMethod(method);
        if (cookie != null) c.setRequestProperty("Cookie", cookie);
        c.setRequestProperty("User-Agent", agent);   // the same name the player uses, so the server sees one viewer
        c.setRequestProperty("X-Aurora-Client", agent);
        c.setRequestProperty("X-Aurora-Device", PlayerActivity.deviceName());
        if (body != null) {
            c.setDoOutput(true);
            c.setRequestProperty("Content-Type", "application/json");
            try (OutputStream o = c.getOutputStream()) {
                o.write(body.getBytes(StandardCharsets.UTF_8));
            }
        }
        int code = c.getResponseCode();
        try (InputStream in = code < 400 ? c.getInputStream() : c.getErrorStream()) {
            ByteArrayOutputStream b = new ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            for (int n; in != null && (n = in.read(buf)) > 0; ) b.write(buf, 0, n);
            return new String[]{String.valueOf(code), b.toString("UTF-8")};
        } finally {
            c.disconnect();
        }
    }

    private static String errorOf(String[] answer, String fallback) {
        try {
            String m = new JSONObject(answer[1]).optString("error");
            if (!m.isEmpty()) return Character.toUpperCase(m.charAt(0)) + m.substring(1) + ".";
        } catch (Exception ignored) {
        }
        return fallback;
    }

    private void run(Runnable r) {
        if (closed) return;
        try {
            io.execute(r);
        } catch (Exception ignored) {   // already shutting down
        }
    }

    private final Runnable refresher = new Runnable() {
        @Override
        public void run() {
            if (closed) return;
            loadChannels();
            ui.postDelayed(this, 60000);
        }
    };

    /** The channel list (for up/down and the programme line) and what this person may record. */
    private void loadChannels() {
        final long watching = current.id;
        run(() -> {
            try {
                final List<Channel> list = new ArrayList<>();
                String[] r = call("GET", "/api/live/channels?limit=200" + (query.isEmpty() ? "" : "&" + query), null);
                JSONArray arr = new JSONObject(r[1]).optJSONArray("channels");
                for (int i = 0; arr != null && i < arr.length(); i++) list.add(Channel.from(arr.getJSONObject(i)));
                Channel mine = null;
                for (Channel c : list) if (c.id == watching) mine = c;
                if (mine == null) {   // opened from the guide or a search: not part of the filtered list
                    JSONArray one = new JSONObject(call("GET", "/api/live/channels?id=" + watching, null)[1]).optJSONArray("channels");
                    if (one != null && one.length() > 0) mine = Channel.from(one.getJSONObject(0));
                }
                boolean can = false;
                long recId = 0;
                String recTitle = "";
                try {
                    JSONObject rec = new JSONObject(call("GET", "/api/live/recordings", null)[1]);
                    can = rec.optBoolean("canRecord");
                    JSONArray recs = rec.optJSONArray("recordings");
                    long now = System.currentTimeMillis() / 1000;
                    for (int i = 0; recs != null && i < recs.length(); i++) {
                        JSONObject x = recs.getJSONObject(i);
                        String st = x.optString("status");
                        if (x.optLong("channelId") != watching || x.optLong("id") == stoppedId) continue;
                        if ("recording".equals(st) || ("scheduled".equals(st) && x.optLong("start") <= now + 30)) {
                            recId = x.optLong("id");
                            recTitle = x.optString("title");
                        }
                    }
                } catch (Exception ignored) {   // an older server without recording
                }
                final Channel found = mine;
                final boolean canNow = can;
                final long rid = recId;
                final String rtitle = recTitle;
                ui.post(() -> {
                    if (closed) return;
                    channels.clear();
                    channels.addAll(list);
                    if (current.id != watching) return;   // changed channel meanwhile; the next load catches up
                    if (found != null) current = found;
                    canRecord = canNow;
                    recordingId = rid;
                    recordingTitle = rtitle;
                    showTitles();
                    Log.i(TAG, "live info channel=" + current.id + " name=" + current.name + " now=" + current.nowTitle + " canRecord=" + canRecord);
                });
            } catch (Exception e) {
                Log.w(TAG, "channel list not loaded: " + e.getMessage());
            }
        });
    }

    // ---- channels ----

    private void tune(long id) {
        started = false;
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        message.setVisibility(View.GONE);
        spinner.setVisibility(View.VISIBLE);
        Log.i(TAG, "live open channel=" + id);
        player.setMediaItem(new MediaItem.Builder().setUri(base + "/api/live/channels/" + id + "/hls/index.m3u8").setMimeType(MimeTypes.APPLICATION_M3U8).build());
        player.prepare();
        player.play();
        showTitles();
        wake();
    }

    private void leave(final long id) {
        run(() -> {
            try {
                call("POST", "/api/live/channels/" + id + "/stop", null);
                Log.i(TAG, "live left channel=" + id);
            } catch (Exception e) {
                Log.w(TAG, "could not tell the server the channel was left: " + e.getMessage());
            }
        });
    }

    private void step(int by) {
        long[] ids = new long[channels.size()];
        for (int i = 0; i < ids.length; i++) ids[i] = channels.get(i).id;
        int to = stepIndex(ids, current.id, by);
        if (to < 0 || channels.get(to).id == current.id) {
            wake();
            return;
        }
        leave(current.id);
        current = channels.get(to);
        recordingId = 0;
        retries = 0;
        tune(current.id);
        loadChannels();
    }

    // ---- problems ----

    private void problem(String text) {
        if (closed) return;
        player.stop();
        getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON); // the TV may sleep on an error screen
        spinner.setVisibility(View.GONE);
        messageText.setText(text);
        message.setVisibility(View.VISIBLE);
        top.setVisibility(View.VISIBLE);
        bottom.setVisibility(View.GONE);
        retryButton.requestFocus();
        Log.w(TAG, "live failed channel=" + current.id + " " + text);
    }

    /** The player only knows "it failed". The server knows why, in plain words, so ask it. */
    private void explain() {
        final long id = current.id;
        final boolean again = started && retries++ < 2;   // it was playing: a hiccup is worth another go
        run(() -> {
            String text = "The channel could not be played. Check that this device can still reach the server.";
            boolean ok = false;
            try {
                String[] r = call("GET", "/api/live/channels/" + id + "/hls/index.m3u8", null);
                ok = "200".equals(r[0]);
                if (!ok) text = errorOf(r, text);
                else text = "The channel stopped sending video. It may be off the air, or your provider may be busy.";
            } catch (Exception ignored) {
            }
            final String shown = text;
            final boolean retry = ok && again;
            ui.post(() -> {
                if (closed || current.id != id) return;
                if (retry) tune(id);
                else problem(shown);
            });
        });
    }

    // ---- recording ----

    private void recordMenu() {
        ui.removeCallbacks(hider);
        if (recordingId > 0) {
            new AlertDialog.Builder(this).setTitle("Recording “" + recordingTitle + "”")
                    .setItems(new String[]{"Stop recording", "Keep recording"}, (d, which) -> {
                        if (which == 0) stopRecording();
                        wake();
                    }).setOnCancelListener(d -> wake()).show();
            return;
        }
        final Channel c = current;
        final List<String[]> choices = recordChoices(c.nowTitle, c.nowStop, System.currentTimeMillis() / 1000, clock(c.nowStop));
        String[] labels = new String[choices.size()];
        for (int i = 0; i < labels.length; i++) labels[i] = choices.get(i)[0];
        new AlertDialog.Builder(this).setTitle("Record " + c.name)
                .setItems(labels, (d, which) -> {
                    startRecording(c, choices.get(which)[1]);
                    wake();
                }).setOnCancelListener(d -> wake()).show();
    }

    private void startRecording(final Channel c, final String key) {
        run(() -> {
            String said;
            try {
                JSONObject b = new JSONObject().put("channelId", c.id);
                if ("prog".equals(key)) b.put("start", c.nowStart).put("stop", c.nowStop).put("title", c.nowTitle).put("desc", c.nowDesc);
                else b.put("minutes", Integer.parseInt(key)).put("title", c.name);
                String[] r = call("POST", "/api/live/recordings", b.toString());
                said = r[0].startsWith("2") ? "Recording started" : errorOf(r, "The recording could not be started.");
                Log.i(TAG, "live record channel=" + c.id + " answer=" + r[0]);
            } catch (Exception e) {
                said = "The recording could not be started: " + e.getMessage();
            }
            final String text = said;
            ui.post(() -> {
                if (closed) return;
                Toast.makeText(LiveActivity.this, text, Toast.LENGTH_LONG).show();
                loadChannels();
            });
        });
    }

    private void stopRecording() {
        final long id = recordingId;
        run(() -> {
            String said;
            try {
                String[] r = call("DELETE", "/api/live/recordings/" + id, null);
                said = r[0].startsWith("2") ? "Recording stopped. Find it under Recordings." : errorOf(r, "The recording could not be stopped.");
                Log.i(TAG, "live record stop id=" + id + " answer=" + r[0]);
            } catch (Exception e) {
                said = "The recording could not be stopped: " + e.getMessage();
            }
            final String text = said;
            ui.post(() -> {
                if (closed) return;
                stoppedId = id;
                recordingId = 0;
                showTitles();
                Toast.makeText(LiveActivity.this, text, Toast.LENGTH_LONG).show();
            });
        });
    }

    // ---- leaving ----

    @Override
    protected void onPause() {
        super.onPause();
        if (isFinishing()) shutDown();
    }

    @Override
    protected void onStop() {
        super.onStop();
        shutDown();
    }

    private void shutDown() {
        if (closed) return;
        leave(current.id);   // queued before the flag is set, so the server frees the channel
        closed = true;
        ui.removeCallbacksAndMessages(null);
        player.release();
        io.shutdown();
        if (!isFinishing()) finish();
    }
}
