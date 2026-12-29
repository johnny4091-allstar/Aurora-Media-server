package com.auroramediaserver.app;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;

import org.json.JSONArray;
import org.json.JSONObject;

import java.net.URLEncoder;

/**
 * "More free TV": the free apps the home screen offers (Tubi, Pluto TV, Red Bull TV and NASA+, in
 * the NASA app). Their shows stay in their own apps: a tile opens the app when it is on the device,
 * or its page in the device's app store (Google Play, or the Amazon Appstore on Fire TV), where
 * the person chooses whether to install it. Nothing is installed by Aurora.
 */
final class FreeTv {
    /** id (as the page knows it), the name to search a store for, the app's package names. */
    static final String[][] APPS = {
            {"tubi", "Tubi", "com.tubitv"},
            {"pluto", "Pluto TV", "tv.pluto.android"},
            {"redbull", "Red Bull TV", "com.nousguide.android.rbtv"},
            {"nasa", "NASA", "gov.nasa"},
    };

    static final String GOOGLE = "google", AMAZON = "amazon", NONE = "none";

    private FreeTv() {
    }

    private static String[] app(String id) {
        for (String[] a : APPS) if (a[0].equals(id)) return a;
        return null;
    }

    /** The store page for an app: its own page on Google Play; a search by name on Amazon, which knows it under its own number. */
    static String storeUri(String store, String pkg, String name) {
        try {
            if (AMAZON.equals(store)) return "amzn://apps/android?s=" + URLEncoder.encode(name, "UTF-8").replace("+", "%20");
        } catch (Exception ignored) {
        }
        return GOOGLE.equals(store) ? "market://details?id=" + pkg : "";
    }

    private static boolean handles(Context c, String uri) {
        return new Intent(Intent.ACTION_VIEW, Uri.parse(uri)).resolveActivity(c.getPackageManager()) != null;
    }

    /** Which store this device has: Fire TV and Fire tablets use Amazon's; other devices Google Play, if they have it. */
    static String store(Context c) {
        boolean amazon = "Amazon".equalsIgnoreCase(Build.MANUFACTURER) || c.getPackageManager().hasSystemFeature("amazon.hardware.fire_tv");
        if (amazon && handles(c, "amzn://apps/android?s=Aurora")) return AMAZON;
        if (handles(c, "market://details?id=com.tubitv")) return GOOGLE;
        if (handles(c, "amzn://apps/android?s=Aurora")) return AMAZON;
        return NONE;
    }

    /** How to start an app that is installed: its TV start screen on a TV, else its usual one. Null: not installed. */
    private static Intent launch(Context c, String[] a) {
        PackageManager pm = c.getPackageManager();
        for (int i = 2; i < a.length; i++) {
            Intent in = pm.getLeanbackLaunchIntentForPackage(a[i]);
            if (in == null) in = pm.getLaunchIntentForPackage(a[i]);
            if (in != null) return in;
        }
        return null;
    }

    /** For the page: {"store":"google","apps":[{"id":"tubi","installed":true},…]}. */
    static String state(Context c) {
        try {
            JSONArray list = new JSONArray();
            for (String[] a : APPS) list.put(new JSONObject().put("id", a[0]).put("installed", launch(c, a) != null));
            return new JSONObject().put("store", store(c)).put("apps", list).toString();
        } catch (Exception e) {
            return "{\"store\":\"none\",\"apps\":[]}";
        }
    }

    /** Opens the app. "ok", or "missing" when it is not (or no longer) installed. */
    static String open(Activity act, String id) {
        String[] a = app(id);
        Intent in = a == null ? null : launch(act, a);
        if (in == null) return "missing";
        in.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        try {
            act.startActivity(in);
            return "ok";
        } catch (ActivityNotFoundException | SecurityException e) {
            return "missing";
        }
    }

    /** Opens the app's page in the store. "ok", or "nostore" when the device has none Aurora can open. */
    static String get(Activity act, String id) {
        String[] a = app(id);
        String uri = a == null ? "" : storeUri(store(act), a[2], a[1]);
        if (uri.isEmpty()) return "nostore";
        try {
            act.startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(uri)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            return "ok";
        } catch (ActivityNotFoundException | SecurityException e) {
            return "nostore";
        }
    }
}
