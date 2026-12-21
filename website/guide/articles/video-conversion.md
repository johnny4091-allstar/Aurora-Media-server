---
title: Video conversion and graphics cards
category: server
order: 5
minutes: 3
platforms: Windows and Linux
summary: When a phone or TV cannot play a file as it is, Aurora converts it while you watch. A graphics card makes that faster and quieter.
numbered: no
related: buffering, no-sound, web-player
---
Every film is stored in some format, and not every phone, TV or browser can play every format. When a device can play a file as it is, Aurora sends it untouched. When it cannot, Aurora **converts** it on the PC while you watch. Sometimes only the sound needs converting (Dolby or DTS sound in a browser, for example), which is quick.

Converting the picture is hard work, especially for 4K films. A graphics card can do it much faster than the processor.

## Choose what converts

Choose `Settings`, then, under **Watching**, `Video conversion`.

![conversion](The choices under “Convert using”. Aurora tests each one on this PC.)

- (1) **The processor** works on every PC, but is slower with 4K films.

The other cards appear when this PC might have the hardware for them: **NVIDIA graphics card** (NVENC), **Intel graphics** (Quick Sync), **AMD graphics card** (Windows) and **Intel or AMD graphics** (Linux). Aurora tests each one as the page opens and marks it **Tested: works on this PC** or **Does not work on this PC**. Choose one that works.

::: note
Converting with a graphics card is part of [Aurora Pass](aurora-pass). Until Aurora Pass goes on sale, it is unlocked in the free download.
:::

## The converter (ffmpeg)

Aurora converts with a free program called ffmpeg. The Windows installer includes it, and the Linux install script installs it. The **Converter** part of the page shows **Ready** when it is working, and how many films are being converted right now. If it says **Missing**, see [A film plays without sound](no-sound).

## Temporary files

While converting, Aurora keeps the converted video for a short while, so skipping back is instant. It clears these files every day by itself; `Clear now` clears them at once.

## Less converting

- The **Android app** plays more formats as they are than a browser does.
- In a browser, choosing a sound track other than the first one means converting.
- Subtitles from discs (picture subtitles) always need converting.
