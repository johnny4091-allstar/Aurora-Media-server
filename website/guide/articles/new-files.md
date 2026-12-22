---
title: When new files do not appear
category: libraries
order: 4
minutes: 3
platforms: Windows and Linux
summary: Aurora looks for new files every hour. Here is how to make it look now, change how often it looks, and what to check when a film still is not there.
related: naming-files, add-a-library
---
When you copy new films into a library folder, Aurora finds them by itself, the next time it looks through the folder: every hour, unless you changed that.

## Look now

Choose `Settings`, then `Libraries`. Next to the library, choose `Scan for new files`. New films usually appear within a minute or two.

![libraries-menu](The Libraries page. Each library has its own Scan for new files button.)

## Change how often Aurora looks

Under **Settings**, **Looking after it**, choose `Automations`. Find **Scan all libraries**.

![tasks](The Scan all libraries task. Change how often it runs, or run it now.)

- (1) `Change schedule` lets you choose every so often (from 5 minutes to 7 days), every day at a set time, or on chosen days. If the PC is off at that time, the scan runs as soon as Aurora is back.
- (2) `Run now` looks through every library straight away.

## Still missing?

Check these, in order:

1. **Is the file in a library's folder?** On the Libraries page, each library lists its folders. A library can hold several; use `Add folder` for another drive.
2. **Is it a video file Aurora reads?** See the list in [Name your files](naming-files#which-files-aurora-reads).
3. **Can Aurora open the folder?** On Linux, Aurora runs as its own account, `aurora`. Let it in with `sudo setfacl -R -m u:aurora:rX /path/to/folder`. On Windows, for a folder on another computer, type its full network path, such as `\\NAS\Movies`, rather than a drive letter: drive letters you set up belong to your own Windows sign-in, and Aurora runs in the background without it.
4. **Is the name understood?** A film named without a year, or an episode without `S01E02`, may show under a strange title. Search for it, or see [Name your files](naming-files).

::: note Unplugged drives
If a drive is unplugged or a network folder is asleep, Aurora keeps its titles in the library instead of deleting them, and picks the drive up again when it comes back.
:::
