---
title: Watch away from home
category: away
order: 1
minutes: 4
platforms: Windows and Linux
summary: Switch on remote access, and Aurora sets up your router and gives you an address that works from anywhere.
related: away-not-working, android-app, add-people
---
Away from home, your phone cannot see the PC on your home network. Aurora can ask your router to let it through, safely, using its secure (https) address.

::: before
- You are signed in as an administrator, on a device at home.
- Every person has a **strong password**: anyone on the internet can reach Aurora's sign-in page once this is on. Sign-in locks for 15 minutes after 10 wrong passwords.
- Your router has **UPnP** switched on. Most do; if not, see [When away from home does not work](away-not-working).
:::

## Switch it on

Choose `Settings`, then, under **Watching**, `Phones & TVs`. In step 3, **Away from home**, switch on **Let me reach Aurora from the internet**.

![remote-away](Step 3 on the Phones & TVs page.)

Aurora asks the router to pass its secure port (2027) to the PC. After a few seconds it says **It works.** and shows the **address to use when you are away from home**, such as `https://203.0.113.24:2027/`.

## Test it properly

Test with the phone's **Wi-Fi switched off**, so it uses mobile data. Many routers do not let a device inside the home use the outside address, so a test on Wi-Fi can fail even when everything works.

## Use the address

- **In the Android app**: choose `Back` on the first page, then `Change server or user`, and type the address. The first time, the app asks whether to **trust this server**: choose `Trust`.
- **In a browser**: open the address. The first time, the browser warns that the connection is not private, because Aurora makes its own security certificate. Choose `Advanced`, then `Proceed`. The connection is still encrypted.

::: tip
The address is your home's internet address. If your provider changes it, the address changes too: check back on this page if it stops working.
:::

::: note
Watching away from home is part of [Aurora Pass](aurora-pass). Until Aurora Pass goes on sale, it is unlocked in the free download.
:::
