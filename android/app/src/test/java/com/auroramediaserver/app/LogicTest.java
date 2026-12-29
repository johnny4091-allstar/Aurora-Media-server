package com.auroramediaserver.app;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

public class LogicTest {
    @Test
    public void addressesPeopleType() {
        assertEquals("http://192.168.1.50:2026", MainActivity.normalizeAddress("192.168.1.50"));
        assertEquals("http://192.168.1.50:2026", MainActivity.normalizeAddress("  192.168.1.50/  "));
        assertEquals("http://192.168.1.50:2026", MainActivity.normalizeAddress("http://192.168.1.50:2026/#/admin/remote"));
        assertEquals("http://192.168.1.50:9000", MainActivity.normalizeAddress("192.168.1.50:9000"));
        assertEquals("https://203.0.113.7:2027", MainActivity.normalizeAddress("203.0.113.7:2027"));
        assertEquals("https://203.0.113.7:2027", MainActivity.normalizeAddress("https://203.0.113.7:2027/"));
        assertEquals("https://203.0.113.7:2027", MainActivity.normalizeAddress("HTTPS://203.0.113.7"));
        assertEquals("http://mypc:2026", MainActivity.normalizeAddress("mypc"));
        assertEquals("https://media.example.com:443", MainActivity.normalizeAddress("media.example.com:443"));
        assertEquals("", MainActivity.normalizeAddress(""));
        assertEquals("", MainActivity.normalizeAddress("   "));
        assertEquals("", MainActivity.normalizeAddress("my pc"));
        assertEquals("", MainActivity.normalizeAddress("ftp://192.168.1.50"));
        assertEquals("", MainActivity.normalizeAddress("192.168.1.50:abc"));
    }

    @Test
    public void freeTvStorePages() {
        assertEquals("market://details?id=com.tubitv", FreeTv.storeUri(FreeTv.GOOGLE, "com.tubitv", "Tubi"));
        assertEquals("amzn://apps/android?s=Red%20Bull%20TV", FreeTv.storeUri(FreeTv.AMAZON, "com.nousguide.android.rbtv", "Red Bull TV"));
        assertEquals("", FreeTv.storeUri(FreeTv.NONE, "gov.nasa", "NASA"));
        // the page's ids, the apps and their package names; Plex is not among them
        assertEquals(4, FreeTv.APPS.length);
        for (String[] a : FreeTv.APPS) {
            assertTrue(a.length >= 3 && a[0].matches("[a-z]+") && a[2].contains("."));
            assertTrue(!a[1].toLowerCase().contains("plex"));
        }
    }

    @Test
    public void versionComparison() {
        assertTrue(Updater.compare("v1.0.6", "1.0.5") > 0);
        assertTrue(Updater.compare("1.10.0", "1.9.9") > 0);
        assertTrue(Updater.compare("2.0", "1.99.99") > 0);
        assertEquals(0, Updater.compare("v1.0.5", "1.0.5"));
        assertEquals(0, Updater.compare("1.0", "1.0.0"));
        assertTrue(Updater.compare("1.0.4", "1.0.5") < 0);
        assertTrue(Updater.compare("garbage", "1.0.0") < 0);
    }

    @Test
    public void trustedCertificatesAreTiedToTheirServer() {
        java.util.Map<String, Object> prefs = new java.util.HashMap<>();
        prefs.put("cert:203.0.113.7:2027", "AA:BB");
        prefs.put("base", "https://203.0.113.7:2027");
        assertTrue(Pins.trustedFor(prefs, "203.0.113.7", "AA:BB"));
        assertTrue(!Pins.trustedFor(prefs, "github.com", "AA:BB"));       // never for another address
        assertTrue(!Pins.trustedFor(prefs, "203.0.113.7", "CC:DD"));      // never a different certificate
        assertTrue(!Pins.trustedFor(prefs, "203.0.113.7", ""));
        assertTrue(Pins.trustedAnywhere(prefs, "AA:BB"));
        assertTrue(!Pins.trustedAnywhere(prefs, "https://203.0.113.7:2027"));
        assertEquals(95, Pins.fingerprint(new byte[]{1, 2, 3}).length());
    }

    @Test
    public void playerTellsTheServerWhatItCanPlay() {
        assertEquals("a,b", PlayerActivity.join(new java.util.LinkedHashSet<>(java.util.Arrays.asList("a", "b"))));
    }

    @Test
    public void channelUpAndDown() {
        long[] ids = {7, 3, 9};
        assertEquals(1, LiveActivity.stepIndex(ids, 7, 1));
        assertEquals(0, LiveActivity.stepIndex(ids, 9, 1));    // wraps round at the end
        assertEquals(2, LiveActivity.stepIndex(ids, 7, -1));   // and at the start
        assertEquals(0, LiveActivity.stepIndex(ids, 42, 1));   // a channel opened from the guide, outside the list
        assertEquals(2, LiveActivity.stepIndex(ids, 42, -1));
        assertEquals(-1, LiveActivity.stepIndex(new long[]{7}, 7, 1));
        assertEquals(-1, LiveActivity.stepIndex(new long[0], 7, 1));
    }

    @Test
    public void recordChoices() {
        java.util.List<String[]> withGuide = LiveActivity.recordChoices("Evening News", 2000, 1000, "8:00 PM");
        assertEquals(5, withGuide.size());
        assertEquals("prog", withGuide.get(0)[1]);
        assertEquals("Evening News (until 8:00 PM)", withGuide.get(0)[0]);
        assertEquals("30", withGuide.get(1)[1]);
        // no guide, or a programme that is about to end: only lengths of time
        assertEquals(4, LiveActivity.recordChoices("", 0, 1000, "").size());
        assertEquals(4, LiveActivity.recordChoices("Evening News", 1010, 1000, "8:00 PM").size());
        assertEquals("180", LiveActivity.recordChoices("", 0, 1000, "").get(3)[1]);
    }
}
