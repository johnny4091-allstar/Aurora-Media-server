---
title: Name your files so Aurora finds them
category: libraries
order: 1
minutes: 4
platforms: Windows and Linux
summary: How to name and arrange movies, TV episodes and music, so Aurora shows the right title, poster and episode.
numbered: no
related: subtitles, fix-a-match, new-files
---
Aurora works out what each file is from its name and its folder. Follow the patterns below and nearly everything matches by itself. You never need to rename files Aurora already shows correctly.

## Movies

Name each film with its title and, in brackets, the year it came out. A folder for each film is optional.

```
Movies/
  Dune (2021).mkv
  The Matrix (1999)/
    The Matrix (1999).mp4
  Blade Runner 2049 (2017).mkv
```

- The **year** matters most: it tells apart films with the same name, such as two versions of *Dune*.
- Extra words that downloads often carry, such as `1080p`, `BluRay` or `x264`, are ignored.
- If the file name has no year, Aurora looks at the folder's name instead.

## TV shows

Put each show in its own folder. Season folders are optional. Name each episode with the show's name and the season and episode numbers, written `S01E02` (season 1, episode 2).

```
TV Shows/
  The Long Coast/
    Season 1/
      The Long Coast S01E01.mkv
      The Long Coast S01E02.mkv
    Season 2/
      The Long Coast S02E01.mkv
```

- `1x02` works too.
- Season folders may be called `Season 1`, `Series 1`, `S01` or just `1`.
- Episodes numbered `S00` show as **Specials**.
- If two shows have the same name, add the year to the folder: `Ghosts (2021)`.

::: warn Not understood yet
- A file holding two episodes, such as `S01E01E02`, shows as the first episode only.
- Episodes named by date (for example daily news) get no episode number.
:::

## Music

Use one folder per artist, and inside it one folder per album:

```
Music/
  Nina Simone/
    Pastel Blues/
      01 - Be My Husband.flac
      02 - Nobody Knows You.flac
```

Aurora takes the artist and album from the folder names, and the song title from the file name (the track number in front is left off).

## Which files Aurora reads

Video: `.mkv`, `.mp4`, `.avi`, `.mov`, `.m4v`, `.wmv`, `.webm`, `.ts`, `.mpg`, `.m2ts` and other common types. Music: `.mp3`, `.flac`, `.m4a`, `.aac`, `.ogg`, `.opus`, `.wav` and more. Other files are skipped.

::: tip
Keep samples, trailers and extras out of your film folders, or Aurora shows them as films too.
:::

## After renaming

Aurora notices changes the next time it looks through your folders (every hour), or straight away if you choose `Scan for new files` on the **Libraries** page. If a title still shows the wrong poster, see [Fix a wrong match or poster](fix-a-match).
