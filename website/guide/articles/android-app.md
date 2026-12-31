---
title: Install the Android and Android TV app
category: watching
order: 1
minutes: 5
platforms: Android phones, tablets, Android TV and Google TV
summary: Install the Aurora app on a phone, tablet, Android TV, Google TV or Fire TV, and connect it to your server.
related: tv-remote, cannot-connect, away-from-home
---
The Aurora app plays more kinds of files without converting them than a web browser does, and it keeps itself up to date. It is not in the Play Store: you download it from Aurora's own page, once.

::: before
- Aurora is running on your PC, and you know your username and password.
- The phone or TV is on the same Wi-Fi as the PC.
:::

## Find your server's address

On the PC, open Aurora and choose `Settings`, then `Phones & TVs`. Step 1, **At home, on the same Wi-Fi**, shows the address to use, such as `http://192.168.1.20:2026`. Write down the numbers.

![remote-app](Settings, Phones & TVs. The app's download button is in step 2.)

## On a phone or tablet: download the app

On the phone, open the browser and go to **aurora-media-server.org/android**. (On the PC's Phones & TVs page, `Download the Android app` gives the same file.)

When the download finishes, open it. The first time, Android asks for permission to install apps from your browser: allow it, then go back and choose `Install`.

## On a TV: download the app

A TV needs an app that can download files. On Android TV and Google TV, install **Downloader** (by AFTVnews) from the Play Store; on Fire TV it is in the Amazon store.

1. Open Downloader and type **aurora-media-server.org/android** with the remote.
2. When the download finishes, choose `Install`.
3. The first time, the TV asks you to allow installing apps from Downloader. Choose `Settings`, switch Downloader on, press `Back`, and choose `Install` again.

Aurora then appears with the TV's other apps.

## Connect to your server

Open Aurora. The first screen is **Connect to your server**.

1. **Server address**: type the numbers you wrote down, such as `192.168.1.20`. At home the numbers are enough; the app adds the rest.
2. **Username** and **Password**: your own Aurora sign-in.
3. Choose `Connect`.

The app remembers the server, so next time it opens straight to your home screen.

::: tip Cannot reach the server?
Check the numbers, that Aurora is running on the PC, and that both are on the same network. More help in [A phone or TV cannot connect](cannot-connect).
:::

## Use it

On a TV, use the arrows and OK on the remote; see [Use Aurora with a TV remote](tv-remote). The `Back` button closes a menu first, then goes back a page. On the first page, `Back` (or the remote's **Menu** button) opens the app's menu:

- `Change server or user` and `Check for app update`.
- `Opening animation`: the robot that writes Aurora with a laser plays each time the app opens. Any button, or a tap, skips it. Turn it off here, or only its sounds with `Its sounds`.
- `Screens`: the app carries its own menus, home screen and settings, so they change when the app updates. Your films, pictures and settings still come from your server. If something looks wrong after an update, choose this to use your server's screens instead, and again to go back.
- `Exit`.

The app shows its own screens with Aurora 1.0.27 or newer on your server; with an older server it shows the server's.

If the PC with Aurora is off when you open the app, it says it **can't reach** the server, and keeps trying by itself every few seconds: switch the PC on and the app carries on.

## More free TV

The home screen has a **More free TV** row with free apps made by other companies: **Tubi**, **Pluto TV**, **Red Bull TV** and **NASA+** (in the NASA app). Choose one to open it. Its shows play in that app; open Aurora again to come back.

If an app isn't on the TV or phone yet, its tile says `Get the app`. Choosing it opens the app's page in Google Play (on a Fire TV, the Amazon Appstore), where you can install it for free. Aurora never installs anything itself. Some of these apps are not offered in every country.

Don't want the row? Turn it off for yourself under `My preferences`, `Home`. An administrator can turn it off for everyone, or leave out some of the apps, under `Settings`, `Phones & TVs`.

## Updates

When there is a new version, the app says **Update available** as it starts. Choose `Update`. The first time, Android asks you to allow updates from Aurora: choose `Open settings`, switch it on, and go back.
