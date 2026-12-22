---
title: Posters and descriptions are missing
category: trouble
order: 2
minutes: 2
platforms: Windows and Linux
summary: Check the poster service is on, look the posters up again, and fix titles that matched the wrong film.
related: fix-a-match, naming-files
numbered: no
---
Posters and descriptions come from The Movie Database (TMDb), an online film database. Aurora looks them up after every scan, and tries again once a day for titles it could not find.

## Check the poster service is on

Choose `Settings`, then, under **Account & more**, `Name & posters`. Under **Posters and descriptions**:

- **Working**: Aurora has the key it needs. Go on to the next part.
- **Off: no key**: you need your own free key from TMDb.

![posters](Paste your own TMDb key here only if posters are off.)

To get a key, make a free account at themoviedb.org, then go to your account's **Settings**, **API**, and ask for an API key for personal use. Paste it into **Your own TMDb key** and choose `Save`.

## Look them up again

On the **Libraries** page, choose `Refresh posters` next to the library. Aurora looks up every title again; matches you fixed by hand are kept.

## A few titles stay blank or wrong

Those titles are usually named in a way Aurora cannot match, for example without the year. See [Name your files](naming-files), or pick the right film by hand: [Fix a wrong match or poster](fix-a-match). **Fix titles & artwork** with **Only those without a poster** switched on lists every title still missing one.

## The PC must be online

Aurora needs the internet to fetch posters. If the PC was offline, posters arrive by themselves once it is back.
