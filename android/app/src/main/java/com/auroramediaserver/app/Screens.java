package com.auroramediaserver.app;

import android.content.Context;
import android.webkit.WebResourceResponse;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * The app's own copy of Aurora's screens (assets/ui, made by scripts/app-ui.py): the page, its
 * scripts, styles, fonts and icons. The app shows these in place of the server's, so the menus,
 * home screen and settings come with the app and change when the app is updated. Everything else
 * (films, pictures, settings, progress) still comes from the server. A server older than
 * {@link #needsServer} gets its own screens instead.
 */
final class Screens {
    final String needsServer;
    private final Context context;
    private final Set<String> files = new HashSet<>();

    Screens(Context context) {
        this.context = context;
        String needs = "99.0.0"; // no copy in this build: always the server's screens
        try (InputStream in = context.getAssets().open("ui/screens.json")) {
            JSONObject j = new JSONObject(read(in));
            needs = j.getString("needsServer");
            JSONArray f = j.getJSONArray("files");
            for (int i = 0; i < f.length(); i++) files.add(f.getString(i));
        } catch (Exception ignored) {
        }
        needsServer = needs;
    }

    /**
     * Whether a server of this version works with the app's screens. A server built from source
     * (0.1.0, as the automated tests run) is taken to be as new as the app.
     */
    boolean fits(String serverVersion) {
        return !files.isEmpty() && serverVersion != null && !serverVersion.isEmpty()
                && ("0.1.0".equals(serverVersion) || Updater.compare(serverVersion, needsServer) >= 0);
    }

    /** The server's version, from its page's <html> tag (data-version, from 1.0.27 on), or "". */
    static String versionOf(String htmlTag) {
        Matcher m = Pattern.compile("data-version=\"([^\"]+)\"").matcher(htmlTag);
        return m.find() ? m.group(1) : "";
    }

    /** The page's <html> tag, or "". */
    static String htmlTag(String page) {
        Matcher m = Pattern.compile("<html[^>]*>").matcher(page);
        return m.find() ? m.group() : "";
    }

    /**
     * The app's copy of the page, with the server's <html> tag (its version and settings, such as
     * whether the opening animation is off) and a mark that the app's screens are showing.
     */
    WebResourceResponse page(String serverTag) {
        try (InputStream in = context.getAssets().open("ui/index.html")) {
            String page = read(in);
            String mine = htmlTag(page);
            if (mine.isEmpty() || serverTag.isEmpty()) return null;
            String tag = serverTag.substring(0, serverTag.length() - 1) + " data-screens=\"app\">";
            page = page.replace(mine, tag);
            return html(page);
        } catch (Exception e) {
            return null;
        }
    }

    static WebResourceResponse html(String page) {
        Map<String, String> headers = new HashMap<>();
        headers.put("Cache-Control", "no-cache");
        try {
            return new WebResourceResponse("text/html", "UTF-8", 200, "OK", headers, new ByteArrayInputStream(page.getBytes("UTF-8")));
        } catch (Exception e) {
            return null;
        }
    }

    static String read(InputStream in) throws java.io.IOException {
        ByteArrayOutputStream b = new ByteArrayOutputStream();
        byte[] buf = new byte[8192];
        for (int n; (n = in.read(buf)) > 0; ) b.write(buf, 0, n);
        return b.toString("UTF-8");
    }

    /** The app's copy of a file of the server's interface, or null when it is not one (or not there). */
    WebResourceResponse serve(String path) {
        if (path == null || !files.contains(path) || "/index.html".equals(path)) return null; // the page: see page()
        try {
            InputStream in = context.getAssets().open("ui" + path);
            Map<String, String> headers = new HashMap<>();
            headers.put("Cache-Control", "no-cache");
            return new WebResourceResponse(mime(path), "UTF-8", 200, "OK", headers, in);
        } catch (Exception e) {
            return null;
        }
    }

    static String mime(String path) {
        if (path.endsWith(".html")) return "text/html";
        if (path.endsWith(".js")) return "application/javascript";
        if (path.endsWith(".css")) return "text/css";
        if (path.endsWith(".png")) return "image/png";
        if (path.endsWith(".woff2")) return "font/woff2";
        if (path.endsWith(".webmanifest")) return "application/manifest+json";
        if (path.endsWith(".json")) return "application/json";
        return "text/plain";
    }
}
