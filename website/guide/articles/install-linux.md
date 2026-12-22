---
title: Install Aurora on Linux
category: start
order: 2
minutes: 5
platforms: Linux PCs and Raspberry Pi 4 or 5
summary: One command installs Aurora as a service on Ubuntu, Debian, Fedora, Arch and more. Docker and a plain download are there too.
related: install-windows, add-a-library, cannot-connect
---
On Linux you can install Aurora three ways. Most people should use the first one: a single command that sets everything up.

::: before
- A 64-bit Linux computer with systemd: a PC, or a Raspberry Pi 4 or 5 running a 64-bit system.
- Your films, shows or music on that computer, or on a drive connected to it.
- A terminal, and the password for `sudo`.
:::

## Run the install command

Open a terminal on the computer and paste this line:

```
curl -fsSL aurora-media-server.org/install.sh | sudo sh
```

The script downloads Aurora, checks the download, installs the video converter (ffmpeg) with your system's package manager, and starts Aurora as a service called `aurora`. It starts again by itself after a restart. If a firewall (ufw or firewalld) is on, it opens the ports Aurora needs.

When it finishes, it prints the address to open, such as `http://192.168.1.20:2026`.

## Let Aurora read your media

Aurora runs as its own account, called `aurora`. If a folder does not show up later, let that account in with this command, using your own folder:

```
sudo setfacl -R -m u:aurora:rX /srv/media
```

## Create your administrator account

Open the address the script printed, in any browser at home. The first page is **Welcome to Aurora**.

![setup](The first page. Fill in the two boxes and create the account.)

- (1) Choose a **username**.
- (2) Choose a **password** of at least 6 characters.
- (3) Choose `Create account`.

Then carry on with [Add your first library](add-a-library).

## Update or remove it

Aurora updates itself from **Settings**, **Updates**, just like on Windows. You can also run the install command again.

To remove Aurora, run the command with `-s uninstall` at the end. Your media is never touched. Add `--purge` as well to delete Aurora's own records in `/var/lib/aurora`.

```
curl -fsSL aurora-media-server.org/install.sh | sudo sh -s uninstall
```

## Other ways: Docker, or a plain download

**Docker.** The image is `ghcr.io/johnny4091-allstar/aurora`, for 64-bit PCs and ARM. Keep Aurora's records in a folder mounted at `/data`, and your media wherever you like, for example with Docker Compose:

```
services:
  aurora:
    image: ghcr.io/johnny4091-allstar/aurora:latest
    network_mode: host
    volumes:
      - ./aurora-data:/data
      - /srv/media:/media:ro
    restart: unless-stopped
```

In Aurora, add your libraries from `/media`. To update, run `docker compose pull` and then `docker compose up -d`.

**A plain download.** `aurora-linux-amd64.tar.gz` (or `arm64`) holds the program and a short README. Install ffmpeg, unpack it, and run `./aurora -data ~/.aurora`.

::: tip Something went wrong?
See what happened with `journalctl -u aurora -n 50`, or read [A phone or TV cannot connect](cannot-connect).
:::
