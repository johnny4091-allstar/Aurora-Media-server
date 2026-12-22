---
title: A film plays without sound
category: trouble
order: 1
minutes: 2
platforms: Browser, phone and TV
summary: Usually the film has Dolby or DTS sound and the converter (ffmpeg) is missing. Here is how to check and fix it.
related: video-conversion, web-player, buffering
numbered: no
---
Many films have Dolby (AC3, E-AC3, TrueHD) or DTS sound, which most browsers and many phones cannot play. Aurora converts that sound while you watch, using a program called ffmpeg. If ffmpeg is missing, the picture plays but the sound does not.

## Check the converter

Choose `Settings`, then `Video conversion`. Under **Converter**:

- **Ready**: the converter works. Go on to the next part.
- **Downloading…**: on Windows, Aurora is fetching it by itself. Wait a few minutes, then play the film again.
- **Missing**: on Windows, reinstall Aurora with the latest installer, which includes it. On Linux, install it with your package manager, for example `sudo apt install ffmpeg`, then restart Aurora with `sudo systemctl restart aurora`.

If you installed ffmpeg somewhere unusual, type its full path into **ffmpeg location**.

## Choose another sound track

Some films have several sound tracks, and the first one may be the silent or commentary one. In a browser, choose `Audio` in the player and pick another. On a TV app, use the audio button in the player.

## Force conversion

In a browser, open the player's **playback mode** button and choose `Always convert (compatibility)`. Aurora then converts both picture and sound, which plays nearly everywhere.

## Still silent?

Check the volume and the mute button (`M`) in the player, and the device's own volume. Try the same film on another device: if it has sound there, the problem is with the first device.
