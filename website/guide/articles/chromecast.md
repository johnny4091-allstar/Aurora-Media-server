---
title: Cast to a TV with Chromecast
category: watching
order: 4
minutes: 3
platforms: Chrome or Edge on a computer
summary: Send a film from Chrome or Edge to a Chromecast or a TV with Google TV, and use the browser as the remote.
related: web-player, dlna, android-app
---
With a Chromecast, or a TV with Chromecast built in, you can start a film in Chrome or Edge on a computer and send it to the TV. The browser page then becomes the remote control.

::: before
- Chrome or Edge on a computer. (Firefox and Safari cannot cast.)
- The Chromecast and the Aurora PC on the same home network.
- The computer must be online: casting uses a small part from Google.
:::

## Open the secure address

Chrome only allows casting from a **secure** page, one whose address starts with `https`. Aurora has one on port 2027, for example `https://192.168.1.20:2027`.

If you opened Aurora at the usual `http://…:2026` address, Chrome and Edge show a `Cast` button with a lock at the top of the page. Choose it to open the secure address.

![remote-cast](Settings, Phones & TVs, Chromecast. “Ready to cast” means this page can cast.)

- (1) **This page** says `Ready to cast` when you can cast from the page you are on, or offers the secure address to open.

::: note “Your connection is not private”
The first time you open the secure address, the browser warns you, because Aurora makes its own security certificate instead of buying one. Choose `Advanced`, then `Proceed`. The connection is still encrypted.
:::

## Cast

Start a film. Press the **cast button** at the top of the player, and choose your TV. Aurora says **Connected to** and the TV's name, and the film moves to the TV.

While casting, the page shows **Casting to** your TV. Use it to pause, skip and change the volume. To stop, press the cast button again and choose `Stop casting`.

## If the TV cannot play the film

Some files need converting for the Chromecast. If Aurora reports that the Chromecast could not load the file, open the player's **playback mode** button, choose `Always convert (compatibility)`, and cast again.
