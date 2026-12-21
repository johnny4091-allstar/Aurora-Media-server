---
title: Smart TVs, consoles and VLC (DLNA)
category: watching
order: 5
minutes: 2
platforms: Smart TVs, games consoles, VLC
summary: Let smart TVs, games consoles and VLC find Aurora on your home network by themselves, without installing anything.
related: android-app, chromecast
---
Many smart TVs, games consoles and media players (such as VLC) can play from a home media server by themselves, using a standard called DLNA. Switch it on, and Aurora appears in their list of sources.

::: warn
DLNA has no sign-in. While it is on, anyone on your home network can browse and play your library. It is never reachable from the internet.
:::

## Switch it on

Choose `Settings`, then, under **Watching**, `Smart TVs (DLNA)`.

![dlna](The Smart TVs (DLNA) page.)

- (1) Switch on **Show Aurora in the source list of TVs and players on my network**.
- (2) Change the **Name shown on the TV** if you like. It starts as “Aurora on” and the PC's name.

Changes are saved straight away.

## Watch on the TV

On the TV, open its source or media list (often called **Sources**, **Media player** or **Home network**) and choose Aurora's name. You will see **Movies**, **TV Shows** and **Music** folders. Shows are sorted by season, and each episode is named like `S01E02 · Title`.

With every video, Aurora also offers the TV a converted copy that nearly every TV can play. Most TVs choose it by themselves when they cannot play the file as it is.

## Aurora does not appear on the TV?

- Make sure the TV and the PC are on the same network, not a guest network.
- On Windows, the installer already lets DLNA through the firewall. On Linux, the install script opens UDP port 1900 if a firewall is on.
- Turn the TV off and on again: some TVs only look for servers when they start.
