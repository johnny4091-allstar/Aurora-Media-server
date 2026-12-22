---
title: A phone or TV cannot connect
category: trouble
order: 3
minutes: 4
platforms: Windows and Linux
summary: Find the right address, make sure Aurora is running, and let it through the firewall.
related: android-app, away-not-working, install-windows, install-linux
numbered: no
---
Work through these checks in order. Most problems are solved by the first two.

## Use the right address

The address is the PC's address on your home network, followed by `:2026`, such as `http://192.168.1.20:2026`. Aurora shows it on the PC under **Settings**, **Phones & TVs**, step 1.

- `localhost` only works on the PC itself. Other devices need the numbers.
- In the Android app, the numbers alone are enough: `192.168.1.20`.
- If the PC's address changes now and then, give it a fixed address in your router's settings (often called **DHCP reservation**).

## Is Aurora running?

On the PC, open `http://localhost:2026` in a browser.

- **Windows**: the Aurora icon next to the clock says **Aurora is running**. If it says stopped, right-click it and choose `Start the server`.
- **Linux**: run `systemctl status aurora`. If it is not running, `sudo systemctl restart aurora`, and see what went wrong with `journalctl -u aurora -n 50`.

## Same network?

The phone or TV must be on the same home network as the PC. A **guest Wi-Fi**, or a phone on mobile data, cannot see the PC. To watch away from home, see [Watch away from home](away-from-home).

## The firewall

Aurora needs **TCP ports 2026 and 2027** (and UDP 1900 for smart TVs).

- **Windows**: the installer adds the rules. If you use another security program with its own firewall, allow **Aurora Media Server** in it too.
- **Linux**: the install script opens the ports in ufw or firewalld. With another firewall, open them yourself.
- **Docker**: use `network_mode: host`, or publish ports 2026, 2027 and 1900/udp.

## Wrong password, or locked out

**Wrong username or password**: usernames and passwords are case-sensitive. An administrator can set a new password under **Settings**, **People**, `Reset password`.

**Too many wrong passwords**: after 10 wrong tries, sign-in locks for 15 minutes. Wait, then try again.

## “Trust this server?” or “not private”

These appear for the secure `https` address, because Aurora makes its own certificate. In the app choose `Trust`; in a browser choose `Advanced`, then `Proceed`.
