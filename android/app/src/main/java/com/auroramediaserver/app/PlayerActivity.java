package com.auroramediaserver.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.graphics.Color;
import android.media.MediaCodecInfo;
import android.media.MediaCodecList;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.View;
import android.view.WindowManager;
import android.webkit.CookieManager;
import android.widget.FrameLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import androidx.media3.common.AudioAttributes;
import androidx.media3.common.C;
import androidx.media3.common.MediaItem;
import androidx.media3.common.MimeTypes;
import androidx.media3.common.PlaybackException;
import androidx.media3.common.Player;
import androidx.media3.common.Tracks;
import androidx.media3.datasource.DefaultHttpDataSource;
import androidx.media3.decoder.ffmpeg.FfmpegLibrary;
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
import java.util.ArrayList;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Plays a video with the device's own decoders (plus bundled sound decoders for Dolby and DTS
 * formats), so the server can hand over the file untouched. If the device cannot handle a
 * file after all, the server is asked to convert it and playback carries on from the same spot.
 */
public class PlayerActivity extends Activity {
    static final String TAG = "AuroraPlayer";

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService io = Executors.newSingleThreadExecutor();
    private ExoPlayer player;
    private PlayerView view;
    private TextView titleView;

    private String base, cookie;
    private long id, nextId;
    private volatile boolean autoNext = true;
    private double serverDuration;
    private boolean direct, converted, ready, closed;
    private boolean keepVideo;      // the conversion asked for is for the sound only
    private ProgressBar spinner;    // shown until the picture starts
    private int autoPlayed;         // episodes started by themselves since the remote was last used
    private int netRetries;         // tries after the network dropped, before giving up
    private boolean backHides;      // Back pressed while the controls showed: it only hides them
    private double startAt;
    private String clientName = "Aurora for Android";

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        Pins.install(this);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        base = getIntent().getStringExtra("base");
        id = getIntent().getLongExtra("id", 0);
        double start = getIntent().getDoubleExtra("start", -1);
        cookie = CookieManager.getInstance().getCookie(base);
        try {
            clientName = "Aurora for Android " + getPackageManager().getPackageInfo(getPackageName(), 0).versionName;
        } catch (Exception ignored) {
        }

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.BLACK);
        view = new PlayerView(this);
        view.setShowSubtitleButton(true);
        view.setShowNextButton(false);
        view.setShowPreviousButton(false);
        view.setControllerShowTimeoutMs(3500);
        root.addView(view, new FrameLayout.LayoutParams(-1, -1));
        titleView = new TextView(this);
        titleView.setTextColor(Color.WHITE);
        titleView.setTextSize(18);
        titleView.setShadowLayer(6, 0, 1, Color.BLACK);
        int pad = (int) (20 * getResources().getDisplayMetrics().density);
        titleView.setPadding(pad, pad, pad, pad);
        root.addView(titleView, new FrameLayout.LayoutParams(-1, -2, Gravity.TOP));
        // Something on screen while the server gets the video ready, and while it buffers.
        view.setShowBuffering(PlayerView.SHOW_BUFFERING_ALWAYS);
        spinner = new ProgressBar(this);
        root.addView(spinner, new FrameLayout.LayoutParams(-2, -2, Gravity.CENTER));
        titleView.setText("Starting…");
        view.setControllerVisibilityListener((PlayerView.ControllerVisibilityListener) v -> titleView.setVisibility(v));
        setContentView(root);
        root.setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);

        Map<String, String> headers = new HashMap<>();
        if (cookie != null) headers.put("Cookie", cookie);
        DefaultHttpDataSource.Factory http = new DefaultHttpDataSource.Factory()
                .setDefaultRequestProperties(headers).setAllowCrossProtocolRedirects(true);
        player = new ExoPlayer.Builder(this,
                new DefaultRenderersFactory(this)
                        .setExtensionRendererMode(DefaultRenderersFactory.EXTENSION_RENDERER_MODE_ON)
                        .setEnableDecoderFallback(true))
                .setMediaSourceFactory(new DefaultMediaSourceFactory(this).setDataSourceFactory(http))
                .setSeekBackIncrementMs(10000).setSeekForwardIncrementMs(30000)
                .build();
        player.setAudioAttributes(new AudioAttributes.Builder().setUsage(C.USAGE_MEDIA).setContentType(C.AUDIO_CONTENT_TYPE_MOVIE).build(), true);
        view.setPlayer(player);
        view.requestFocus();
        player.addListener(new Player.Listener() {
            @Override
            public void onPlaybackStateChanged(int state) {
                keepOn();
                if (state == Player.STATE_READY) netRetries = 0;
                if (state == Player.STATE_READY && !ready) {
                    ready = true;
                    spinner.setVisibility(View.GONE);
                    Log.i(TAG, "playing id=" + id + " mode=" + (direct ? "direct" : "converted") + " video=" + player.getVideoFormat() + " audio=" + player.getAudioFormat());
                }
                if (state == Player.STATE_ENDED) ended();
            }

            @Override
            public void onIsPlayingChanged(boolean playing) {
                if (!playing) save(false);
            }

            @Override
            public void onPlayWhenReadyChanged(boolean playWhenReady, int reason) {
                keepOn();
            }

            @Override
            public void onTracksChanged(Tracks tracks) {
                // A file can open fine and still have a picture or sound this device cannot decode.
                for (Tracks.Group g : tracks.getGroups()) {
                    if ((g.getType() == C.TRACK_TYPE_VIDEO || g.getType() == C.TRACK_TYPE_AUDIO) && !g.isSupported() && !anySupported(tracks, g.getType())) {
                        // only the sound: the server repackages it and leaves the picture alone
                        fallback("this device cannot decode " + g.getMediaTrackGroup().getFormat(0).sampleMimeType, g.getType() == C.TRACK_TYPE_AUDIO);
                        return;
                    }
                }
            }

            @Override
            public void onPlayerError(PlaybackException e) {
                // the Wi-Fi dropped for a moment: carry on in the same way rather than converting
                if (network(e) && netRetries < 3 && !closed) {
                    netRetries++;
                    Log.w(TAG, "network problem, trying again: " + e.getErrorCodeName());
                    ui.postDelayed(() -> { if (!closed) { player.prepare(); player.play(); } }, 2000L * netRetries);
                    return;
                }
                fallback(e.getErrorCodeName(), false);
            }
        });
        open(start, false);
        ui.postDelayed(ticker, 10000);
    }

    private static boolean network(PlaybackException e) {
        return e.errorCode == PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED
                || e.errorCode == PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT
                || e.errorCode == PlaybackException.ERROR_CODE_IO_UNSPECIFIED;
    }

    /** The screen stays on while a video plays or loads, not while it is paused or over. */
    private void keepOn() {
        if (player == null) return;
        int st = player.getPlaybackState();
        boolean on = player.getPlayWhenReady() && st != Player.STATE_ENDED && st != Player.STATE_IDLE;
        if (on) getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
    }

    // ---- remote control ----

    @Override
    public boolean dispatchKeyEvent(KeyEvent e) {
        int k = e.getKeyCode();
        if (e.getAction() == KeyEvent.ACTION_DOWN) {
            autoPlayed = 0;
            // Back first hides the controls, as on other TV apps; pressed again, it leaves.
            if (k == KeyEvent.KEYCODE_BACK && view.isControllerFullyVisible()) {
                backHides = true;
                view.hideController();
                return true;
            }
            // With the controls hidden, left and right skip back and forward.
            if (ready && !view.isControllerFullyVisible() && (k == KeyEvent.KEYCODE_DPAD_LEFT || k == KeyEvent.KEYCODE_DPAD_RIGHT)) {
                if (k == KeyEvent.KEYCODE_DPAD_LEFT) player.seekBack();
                else player.seekForward();
                view.showController();
                return true;
            }
        } else if (e.getAction() == KeyEvent.ACTION_UP && k == KeyEvent.KEYCODE_BACK && backHides) {
            backHides = false;
            return true;
        }
        // The player gets every key even when nothing on screen has focus, which happens on
        // older Android TVs once the controls hide: OK, play/pause and the arrows keep working.
        return view.dispatchKeyEvent(e) || super.dispatchKeyEvent(e);
    }

    private static boolean anySupported(Tracks tracks, int type) {
        for (Tracks.Group g : tracks.getGroups()) if (g.getType() == type && g.isSupported()) return true;
        return false;
    }

    private final Runnable ticker = new Runnable() {
        @Override
        public void run() {
            if (closed) return;
            save(false);   // also while paused, so the server knows the player is still open
            ui.postDelayed(this, 10000);
        }
    };

    // ---- what this device can play ----

    /** Video formats the device has a decoder for, in the server's names. */
    static Set<String> videoCodecs() {
        Map<String, String> names = new HashMap<>();
        names.put("video/avc", "h264");
        names.put("video/hevc", "hevc");
        names.put("video/av01", "av1");
        names.put("video/x-vnd.on2.vp9", "vp9");
        names.put("video/x-vnd.on2.vp8", "vp8");
        names.put("video/mp4v-es", "mpeg4");
        names.put("video/mpeg2", "mpeg2");
        names.put("video/wvc1", "vc1");
        Set<String> out = new LinkedHashSet<>();
        try {
            for (MediaCodecInfo info : new MediaCodecList(MediaCodecList.REGULAR_CODECS).getCodecInfos()) {
                if (info.isEncoder()) continue;
                for (String t : info.getSupportedTypes()) {
                    String n = names.get(t.toLowerCase());
                    if (n != null) out.add(n);
                }
            }
        } catch (Exception ignored) {
        }
        if (out.isEmpty()) out.add("h264");
        return out;
    }

    /** Sound formats: the ones every Android device plays, plus those the bundled decoders add. */
    static Set<String> audioCodecs() {
        Set<String> out = new LinkedHashSet<>();
        for (String s : new String[]{"aac", "mp3", "flac", "opus", "vorbis", "pcm"}) out.add(s);
        String[][] extra = {{"ac3", MimeTypes.AUDIO_AC3}, {"eac3", MimeTypes.AUDIO_E_AC3}, {"dts", MimeTypes.AUDIO_DTS}, {"truehd", MimeTypes.AUDIO_TRUEHD},
                {"alac", MimeTypes.AUDIO_ALAC}, {"mp2", MimeTypes.AUDIO_MPEG_L2}};
        try {
            if (FfmpegLibrary.isAvailable()) {
                for (String[] e : extra) if (FfmpegLibrary.supportsFormat(e[1])) out.add(e[0]);
            }
        } catch (Throwable ignored) {
        }
        return out;
    }

    static String join(Set<String> s) {
        StringBuilder sb = new StringBuilder();
        for (String v : s) sb.append(sb.length() > 0 ? "," : "").append(v);
        return sb.toString();
    }

    static String capsQuery() {
        return "native=1&vc=" + join(videoCodecs()) + "&ac=" + join(audioCodecs()) + "&ct=mp4,mkv,webm,ts,mpg,flv,ogg,wav,mp3,flac,aac,avi";
    }

    // ---- talking to the server ----

    private String request(String method, String path, String body) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(base + path).openConnection();
        c.setConnectTimeout(15000);
        c.setReadTimeout(30000);
        c.setRequestMethod(method);
        if (cookie != null) c.setRequestProperty("Cookie", cookie);
        c.setRequestProperty("X-Aurora-Client", clientName);
        c.setRequestProperty("X-Aurora-Device", deviceName());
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
            if (code >= 400) throw new Exception("server answered " + code);
            return b.toString("UTF-8");
        } finally {
            c.disconnect();
        }
    }

    /** Looks the item up and starts it. start < 0 means "where I left off". */
    private void open(final double start, final boolean convert) {
        ready = false;
        startAt = start;
        spinner.setVisibility(View.VISIBLE);
        final long item = id;
        io.execute(() -> {
            try {
                JSONObject m = new JSONObject(request("GET", "/api/media/" + item, null));
                JSONObject st = new JSONObject(request("GET", "/api/media/" + item + "/streams", null));
                JSONObject nx = new JSONObject(request("GET", "/api/media/" + item + "/next", null));
                // the viewer's own choices from Settings > Playback (older servers have none)
                JSONObject prefs = new JSONObject();
                try { prefs = new JSONObject(request("GET", "/api/prefs", null)); } catch (Exception ignored) { }
                final String audioLang = prefs.optString("audioLang"), subLang = prefs.optString("subLang", "eng");
                final boolean subsOn = "on".equals(prefs.optString("subMode"));
                autoNext = prefs.optBoolean("autoNext", true);
                String pick = "";
                JSONArray tracks = st.optJSONArray("audio");
                for (int i = 1; !audioLang.isEmpty() && tracks != null && i < tracks.length(); i++) {
                    if (audioLang.equals(tracks.getJSONObject(i).optString("lang"))) { pick = "&a=" + i; break; }
                }
                JSONObject play = new JSONObject(request("GET", "/api/media/" + item + "/play?" + capsQuery() + pick + (convert ? "&transcode=1" + (keepVideo ? "&keep=video" : "") : ""), null));
                final boolean isDirect = play.optBoolean("direct");
                String title = m.optString("title");
                if ("show".equals(m.optString("kind"))) title = m.optString("show") + " — S" + m.optInt("season") + "E" + m.optInt("episode");
                else if (m.optInt("year") > 0) title += " (" + m.optInt("year") + ")";
                double pos = start;
                if (pos < 0) pos = !m.optBoolean("watched") && m.optDouble("position", 0) > 10 ? m.optDouble("position", 0) : 0;
                final List<MediaItem.SubtitleConfiguration> subs = new ArrayList<>();
                JSONArray arr = st.optJSONArray("subs");
                for (int i = 0; arr != null && i < arr.length(); i++) {
                    JSONObject s = arr.getJSONObject(i);
                    String u = s.optString("url");
                    // played as-is, the player reads subtitles inside the file itself
                    if (u.isEmpty() || (isDirect && s.optString("id").startsWith("emb:"))) continue;
                    subs.add(new MediaItem.SubtitleConfiguration.Builder(Uri.parse(base + u)).setMimeType(MimeTypes.TEXT_VTT)
                            .setLanguage(s.optString("lang").isEmpty() ? null : s.optString("lang")).setLabel(s.optString("label")).build());
                }
                final String url = base + play.getString("url"), shown = title;
                final double at = pos, dur = m.optDouble("duration", 0);
                final long next = nx.optLong("id", 0);
                ui.post(() -> {
                    if (closed) return;
                    direct = isDirect;
                    nextId = next;
                    serverDuration = dur;
                    titleView.setText(shown);
                    if (!play.optString("warning").isEmpty()) Toast.makeText(PlayerActivity.this, play.optString("warning"), Toast.LENGTH_LONG).show();
                    MediaItem.Builder b = new MediaItem.Builder().setUri(url).setSubtitleConfigurations(subs);
                    if (!isDirect) b.setMimeType(MimeTypes.APPLICATION_M3U8);
                    Log.i(TAG, "open id=" + item + " mode=" + play.optString("mode") + " at=" + (long) at);
                    player.setTrackSelectionParameters(player.getTrackSelectionParameters().buildUpon()
                            .setPreferredAudioLanguage(audioLang.isEmpty() ? null : audioLang)
                            .setPreferredTextLanguage(subsOn ? subLang : null).build());
                    player.setMediaItem(b.build(), (long) (at * 1000));
                    player.prepare();
                    player.play();
                });
            } catch (final Exception e) {
                ui.post(() -> fail("Aurora could not get this video ready (" + e.getMessage() + "). Check that the PC with Aurora is on and connected."));
            }
        });
    }

    private void fallback(String why, boolean soundOnly) {
        if (closed) return;
        Log.w(TAG, "playback problem: " + why + " direct=" + direct + " converted=" + converted);
        if (direct && !converted) {
            converted = true;
            keepVideo = soundOnly;
            double at = Math.max(0, player.getCurrentPosition() / 1000.0);
            player.stop();
            Toast.makeText(this, "This device cannot play the file as it is. The server is converting it.", Toast.LENGTH_LONG).show();
            open(at, true);
        } else {
            fail("This device could not play it, even converted (" + why + ").");
        }
    }

    /** A problem the person can see and act on with the remote: try again, or close. */
    private void fail(String msg) {
        if (closed || isFinishing()) return;
        Log.e(TAG, msg);
        spinner.setVisibility(View.GONE);
        final double at = ready ? Math.max(0, player.getCurrentPosition() / 1000.0) : startAt;
        new AlertDialog.Builder(this)
                .setTitle("This video could not be played")
                .setMessage(msg)
                .setPositiveButton("Try again", (d, w) -> {
                    netRetries = 0;
                    player.stop();
                    open(at, converted);
                })
                .setNegativeButton("Close", (d, w) -> finish())
                .setOnCancelListener(d -> finish())
                .show();
    }

    private void save(final boolean watched) {
        save(watched, false);
    }

    /** Human-readable device name for the server's dashboard, e.g. "Amazon AFTSS". */
    static String deviceName() {
        String maker = android.os.Build.MANUFACTURER == null ? "" : android.os.Build.MANUFACTURER, model = android.os.Build.MODEL == null ? "" : android.os.Build.MODEL;
        String name = model.toLowerCase().startsWith(maker.toLowerCase()) ? model : maker + " " + model;
        name = name.trim().replaceAll("[^\\x20-\\x7E]", "");
        return name.isEmpty() ? "Android device" : name;
    }

    private void save(final boolean watched, final boolean stopped) {
        if (player == null || (!ready && !stopped)) return;
        final boolean paused = !player.isPlaying();
        final double pos = player.getCurrentPosition() / 1000.0;
        long d = player.getDuration();
        final double dur = direct && d > 0 && d != C.TIME_UNSET ? d / 1000.0 : serverDuration;
        final boolean early = !ready || (!watched && pos < 3);   // too early to save a position; still tell the dashboard
        if (early && !stopped) return;
        final long item = id;
        io.execute(() -> {
            try {
                JSONObject b = new JSONObject().put("position", pos).put("duration", dur);
                if (watched) b.put("watched", true);
                if (paused) b.put("paused", true);
                if (stopped) b.put("stopped", true);
                request("POST", "/api/media/" + item + (early ? "/ping" : "/progress"), b.toString());
                Log.i(TAG, "progress saved id=" + item + " position=" + (long) pos + (watched ? " watched" : ""));
            } catch (Exception e) {
                Log.w(TAG, "progress not saved: " + e.getMessage());
            }
        });
    }

    private void ended() {
        save(true);
        if (nextId > 0 && autoNext) {
            // After three episodes in a row with nobody touching the remote, ask before playing
            // on: the TV may be off, and the rest of the season would be marked as watched.
            if (++autoPlayed >= 3) askStillWatching();
            else playNext();
        } else {
            finish();
        }
    }

    private void playNext() {
        id = nextId;
        converted = keepVideo = false;
        netRetries = 0;
        titleView.setText("Starting…");
        open(0, false);
    }

    private void askStillWatching() {
        if (closed || isFinishing()) return;
        new AlertDialog.Builder(this)
                .setTitle("Still watching?")
                .setMessage("The next episode is ready.")
                .setPositiveButton("Keep watching", (d, w) -> {
                    autoPlayed = 0;
                    playNext();
                })
                .setNegativeButton("Stop", (d, w) -> finish())
                .setOnCancelListener(d -> finish())
                .show();
    }

    @Override
    protected void onPause() {
        super.onPause();
        if (isFinishing()) shutDown();   // Back was pressed: tell the server now, onStop can come seconds later
    }

    @Override
    protected void onStop() {
        super.onStop();
        shutDown();
    }

    private void shutDown() {
        if (closed) return;
        save(false, true);
        closed = true;
        ui.removeCallbacks(ticker);
        player.release();
        io.shutdown();
        if (!isFinishing()) finish();
    }
}
