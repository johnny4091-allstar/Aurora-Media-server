---
title: When away from home does not work
category: away
order: 2
minutes: 4
platforms: Windows and Linux
summary: What Aurora's messages mean, how to switch on UPnP or forward the port by hand, and what to do when your provider shares one address.
numbered: no
related: away-from-home, cannot-connect
---
If Aurora says **Not working.** under **Away from home**, the message below it says why. Find it here.

## “Your router did not answer”

Aurora asks the router to open the port using **UPnP**, and the router did not answer. Either:

- **Switch on UPnP**: open your router's settings page (often `192.168.1.1` or `192.168.0.1`, printed on the router), find **UPnP**, switch it on, then choose `Try again` in Aurora. Or:
- **Forward the port yourself**: in the router's settings, find **Port forwarding** (sometimes **Virtual server** or **NAT**), and send **TCP port 2027** to the Aurora PC's address. Then choose `Try again`.

Forward only port 2027, the secure one. Do not forward 2026.

## “Your router refused to open port”

The router answered but said no, often because another device already uses that port. Forward TCP port 2027 by hand, as above.

## “Your internet provider does not give your home its own public address”

Some providers, especially mobile and satellite ones, share one internet address between many homes (this is called CGNAT). Nothing on your router can open a door through it. You can ask your provider for a **public IPv4 address** (some do it for free, some charge), or use a VPN such as Tailscale to reach your home network from your phone.

## “The HTTPS port is turned off”

The secure port has been switched off. Under **Settings**, **Ports & security**, set the secure port (2027 normally), restart Aurora, and try again.

## It says “It works.” but the phone cannot connect

- Test with the phone's **Wi-Fi off**: many routers do not allow the outside address from inside the home.
- Check you typed `https://` and `:2027` at the end.
- In a browser, choose `Advanced`, then `Proceed` on the warning page.
- If your home's address changed, the old address stops working. Look at the Phones & TVs page for the new one.
