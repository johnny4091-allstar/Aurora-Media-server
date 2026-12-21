---
title: Install Aurora on Windows
category: start
order: 1
minutes: 5
platforms: Windows 10 and 11
summary: Download the installer, run it, and create your administrator account. Aurora then runs in the background whenever the PC is on.
related: install-linux, add-a-library, cannot-connect
---
Aurora runs on the PC where your films are. You install it once; after that it starts by itself with Windows, and everyone at home watches from their own phone, TV or browser.

::: before
- A PC with Windows 10 or 11 (64-bit) that stays on while people watch.
- Your films, shows or music on that PC, or on a drive connected to it.
- An administrator account on the PC (Windows asks for permission while installing).
:::

## Download the installer

Go to the [download page](/download.html) and, under Windows, choose `Download installer`. You get one file, `AuroraSetup.exe`.

::: note Windows protected your PC?
New programs sometimes show this blue warning. Choose `More info`, then `Run anyway`.
:::

## Run it

Open `AuroraSetup.exe` and follow the steps. Aurora installs into `C:\Program Files\Aurora`, together with the video converter it uses (ffmpeg), and sets itself up as a Windows service. That means it keeps running in the background, even when nobody is signed in to the PC, and starts again by itself after a restart.

The installer also lets Aurora through Windows Firewall, so phones and TVs at home can reach it.

On the last page, leave **Open Aurora** ticked and choose `Finish`.

## Create your administrator account

Aurora opens in your browser at `http://localhost:2026`. The first page is **Welcome to Aurora**.

![setup](The first page. Fill in the two boxes and create the account.)

- (1) Choose a **username**, for example your first name.
- (2) Choose a **password** of at least 6 characters.
- (3) Choose `Create account`.

This first account is the administrator: it can change settings and add other people. Remember the password; you need it on every new phone or TV.

::: warn
For safety, this first page only works on the PC itself. If you open Aurora from another device before the account exists, it asks you to go to the PC.
:::

## Find Aurora later

There is no desktop icon. Use either of these:

- The **Aurora icon** in the corner of the taskbar, next to the clock. Click it to open Aurora. Right-click it for `Open Aurora`, `Restart the server` and `Stop the server`.
- Any browser on the PC: go to `http://localhost:2026`.

From another device at home, use the PC's address instead of `localhost`. Aurora shows it under **Settings**, **Phones & TVs**. See [Install the Android and Android TV app](android-app).

## Next: add your films

Aurora is empty until you show it where your files are. Carry on with [Add your first library](add-a-library).

## Remove Aurora

Open Windows **Settings**, **Apps**, find **Aurora Media Server** and choose `Uninstall`. Your films are never touched. Aurora's own records (users, watch history, settings) stay in `C:\ProgramData\Aurora` in case you install it again; delete that folder if you do not need them.
