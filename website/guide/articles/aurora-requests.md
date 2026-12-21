---
title: Set up Aurora Requests
category: requests
order: 1
minutes: 6
platforms: Windows and Linux
summary: Install Aurora Requests, the separate server where your household finds new films and series and asks for the ones you do not have.
related: connect-requests, add-people
---
**Aurora Requests** is a separate, optional program. People sign in with their Aurora accounts, browse new and popular films and series, and ask for the ones that are not in your library yet. You approve or decline each request, and Aurora Requests can pass approved ones to Radarr and Sonarr, if you use them.

::: before
- Aurora is installed and working, and you know the administrator's username and password.
- Aurora Requests can run on the same PC as Aurora or on another one. It uses port 2028.
:::

## Install it

- **Windows**: on the [download page](/download.html), under Aurora Requests, choose `Download for Windows` and run `AuroraRequestsSetup.exe`. It installs as a service, lets port 2028 through the firewall, and adds **Aurora Requests** to the Start menu.
- **Linux**: run the install command with `-s requests` at the end:

```
curl -fsSL aurora-media-server.org/install.sh | sudo sh -s requests
```

- **Docker**: the image is `ghcr.io/johnny4091-allstar/aurora-requests`, with its data in `/data` and port 2028.

Aurora Requests keeps itself up to date.

## Connect it to Aurora

Open Aurora Requests in a browser: `http://localhost:2028` on the same PC, or the PC's address with `:2028`. The first page is **Connect to Aurora Media Server**.

1. **Aurora's address**: if Aurora runs on the same PC, leave `http://localhost:2026`. Otherwise type its address, such as `http://192.168.1.20:2026`.
2. Choose **Name and password**, and type Aurora's administrator username and password. (Or choose **Access key** and paste one made in Aurora under **Settings**, **Access keys**.)
3. Choose `Connect`.

From then on, everyone signs in to Aurora Requests with their usual Aurora username and password.

## Choose who can do what

In Aurora Requests, open **Settings**, **Access & limits**. By default people can **request movies**, **request series** and **report problems**. You can also let them **approve their own requests**, **see everyone's requests**, **manage requests** or **choose server and quality**. Aurora administrators can always do everything.

## Optional: Radarr and Sonarr

Under **Settings**, **Radarr & Sonarr**, choose `Add a Radarr server` or `Add a Sonarr server`. Type its address and its API key (in Radarr or Sonarr under **Settings**, **General**), choose `Connect`, then pick the quality profile and folder.

Without Radarr or Sonarr, an approved request simply waits until the film appears in your library.

## Optional: notifications

Under **Settings**, **Notifications**, choose `Add a channel` to send news of new requests and approvals by email, Discord, Slack, Telegram, Pushover, Gotify, ntfy or a webhook. `Send a test` checks it works.

Next, show requests inside Aurora itself: [Show requests inside Aurora](connect-requests).
