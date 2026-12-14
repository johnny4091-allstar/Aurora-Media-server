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
    public void versionComparison() {
        assertTrue(Updater.compare("v1.0.6", "1.0.5") > 0);
        assertTrue(Updater.compare("1.10.0", "1.9.9") > 0);
        assertTrue(Updater.compare("2.0", "1.99.99") > 0);
        assertEquals(0, Updater.compare("v1.0.5", "1.0.5"));
        assertEquals(0, Updater.compare("1.0", "1.0.0"));
        assertTrue(Updater.compare("1.0.4", "1.0.5") < 0);
        assertTrue(Updater.compare("garbage", "1.0.0") < 0);
    }
}
