---
title: Back up and restore
category: server
order: 3
minutes: 3
platforms: Windows and Linux
summary: Aurora backs up your users, watch history and settings every day. Make one now, keep a copy somewhere safe, and bring one back.
numbered: no
related: updates, recordings-folder
---
A backup is one small `.zip` file with everything Aurora knows: users and passwords, watch history, My List, libraries and settings. It does not include your films: those stay where they are, and Aurora never changes them.

Aurora makes a backup by itself **every day** and keeps the newest seven.

## Make one now

Choose `Settings`, then, under **Looking after it**, `Backups`.

![backup](The Backups page. Back up now makes one straight away.)

Choose `Back up now`. The new backup appears at the top of the list.

## Keep a copy somewhere else

Backups are kept in the `backups` folder inside Aurora's data folder, on the same PC. If that PC's drive fails, they go with it. Now and then, choose `Download` next to a backup and keep the file somewhere else: another drive, or cloud storage.

## Bring a backup back

1. On the Backups page, choose `Restore` next to the backup. (To use a file you downloaded, choose **Restore from a file** and pick the `.zip` first; it is added to the list.)
2. Read the message and confirm.

Users, watch history, libraries and settings go back to how they were. Aurora restarts, and everyone has to sign in again. Your films are not touched. This PC keeps its own ports, Aurora Pass key and security certificate.

## Moving to a new PC

Install Aurora on the new PC, then restore a backup from the old one with **Restore from a file**. If your films are in different folders on the new PC, change the libraries' folders afterwards on the **Libraries** page.

## Change when backups are made

Under **Settings**, **Automations**, the task **Back up the database** runs every 24 hours. Choose `Change schedule` to pick another time, such as every night at 03:00.
