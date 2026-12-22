---
title: Updates
category: server
order: 4
minutes: 2
platforms: Windows and Linux
summary: Check for a new version, install it in one click, or let Aurora update itself. The Android app updates itself too.
numbered: no
related: backups, android-app
---
New versions of Aurora bring fixes and new features. Updating takes a minute and keeps all your settings.

## Check now

Choose `Settings`, then, under **Looking after it**, `Updates`.

![updates](The Updates page. Check now asks whether there is a newer version.)

- (1) Choose `Check now`. Aurora shows the **newest version**. If it is newer than yours, choose `Install and restart`. Playback stops for a few seconds while Aurora restarts.

`What is new` lists the changes. When an update is ready, the [Overview](overview) shows it too, with `Install now`.

## Let Aurora update itself

Switch on **Install new versions automatically**. Aurora then checks every 6 hours, checks the download is genuine, and restarts itself to install it.

Updates marked as **required**, usually important fixes, install within 6 hours even when this is off.

## Updates arrive in steps

A new version is offered to a few servers first, and to everyone over the next days. If `Check now` says **No new version is being offered to this server right now**, yours will come soon.

::: note Still on the old version after an update?
If you start Aurora by opening its program yourself (not as a service), a version before 1.0.27 could restart itself on the old version after installing an update, and then install it again. Close Aurora and open it once more: it starts on the new version. From 1.0.27 on, it restarts on the new version by itself.
:::

## On Linux with Docker

A container cannot update itself. Run `docker compose pull`, then `docker compose up -d`.

## The Android app

The app checks for a new version each time it starts and shows **Update available**. See [Install the Android and Android TV app](android-app#updates).
