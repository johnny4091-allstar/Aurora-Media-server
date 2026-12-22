---
title: Add live TV channels
category: live
order: 1
minutes: 4
platforms: Windows and Linux
summary: Add channels from an M3U playlist, an Xtream Codes account or an HDHomeRun antenna tuner, with a TV guide.
related: record, recordings-folder, aurora-pass
---
Aurora does not come with channels of its own. It plays the channels you already have: from a TV provider that gives you a playlist or an Xtream login, or from an aerial or cable through an HDHomeRun tuner.

::: before
- You are signed in as an administrator.
- From your provider: a playlist address (often ending in `.m3u` or `.m3u8`), or an Xtream server address with a username and password. Or an HDHomeRun tuner on your home network.
:::

## Open Live TV in Settings

Choose `Settings`, then, under **Your server**, `Live TV`. Scroll to **Add a source**.

## Fill in the form

![livetv-add](The “Add a source” form. The boxes change with the kind of source.)

- (1) **Kind**: choose `M3U playlist`, `Xtream Codes account` or `HDHomeRun tuner`.
- (2) The **address**: the playlist's web address (or a playlist file on the PC), the Xtream server's address, or the tuner's address. For a tuner, `Find tuners on my network` fills it in for you. For Xtream, also type the **username** and **password**.
- (3) A **name**, for example “Living room antenna”.
- (4) Choose `Add source`.

Aurora connects and reads the channel list. Films and series in a provider's playlist are left out; only live channels are added.

## The TV guide

- An **Xtream** account brings its own guide.
- An **M3U** playlist that names a guide uses it by itself. If yours does not, paste a guide address (XMLTV, ending in `.xml` or `.xml.gz`) into **TV guide address**.
- An **HDHomeRun** tuner has no free guide; paste one into **TV guide address** if you have one.

Channel lists and guides refresh by themselves twice a day. To refresh now, choose `Refresh` next to the source.

## Watch

`Live TV` now appears in the main menu, with **Channels**, **Guide** and **Recordings**. Carry on with [Watch and record live TV](record).

::: note
Live TV and recording are part of [Aurora Pass](aurora-pass). Until Aurora Pass goes on sale, everything is unlocked in the free download.
:::
