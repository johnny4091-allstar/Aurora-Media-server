# Aurora website and Aurora Pass licence server

`public/` is the website (built by `python3 build.py`). `netlify/` is the licence
server, which runs on the same Netlify site under `/api/`.

## Try it on your own computer

```
AURORA_ADMIN_PASSWORD=some-long-password node dev-server.mjs   # http://localhost:8888
npm test
```

## How a licence works

1. Someone pays through a Stripe payment link. Stripe tells `/api/stripe/webhook`.
2. The server makes a key (`AURA-XXXXX-XXXXX-XXXXX-XXXXX`) and Stripe sends the
   buyer to `/thanks.html?session_id=...`, which shows it.
3. The buyer pastes the key into their Aurora server, which calls
   `/api/license/activate`. It gets back a signed token, good for 14 days, and
   asks again every day. Aurora checks the signature with the public key from
   `/api/license/pubkey`, so it needs no internet in between.
4. One key runs one server. Moving it to another computer is allowed three times
   in 30 days.
5. Renewals extend the key; a cancelled subscription runs to the end of the time
   paid for; a full refund cancels the key.

`/admin.html` lists every key and lets you make, cancel, restore, extend or free one.

## Settings (Netlify → Project configuration → Environment variables)

| Name | What it is |
| --- | --- |
| `AURORA_ADMIN_PASSWORD` | Password for `/admin.html`, 12 characters or more. The page stays locked until this is set. |
| `STRIPE_WEBHOOK_SECRET` | The signing secret Stripe shows for the webhook (starts `whsec_`). |
| `AURORA_PASS_ON_SALE` | Set to `yes` on the day you start selling. Until then every Aurora server leaves the extras unlocked; from then on they need a key. Aurora servers ask twice a day, so the change reaches them within 12 hours. |

Mark the first two as secret, and publish the site again after changing them.

## Connecting Stripe

1. Create three payment links (monthly $2.99, yearly $24.99, lifetime $79.99).
   On each, set "After payment" to "Don't show confirmation page" and send people to
   `https://YOUR-SITE/thanks.html?session_id={CHECKOUT_SESSION_ID}`.
2. Add a webhook to `https://YOUR-SITE/api/stripe/webhook` for these events:
   `checkout.session.completed`, `invoice.paid`, `customer.subscription.updated`,
   `customer.subscription.deleted`, `charge.refunded`.
3. Put the webhook's signing secret in `STRIPE_WEBHOOK_SECRET`.
4. Paste the three payment link addresses into `public/config.js`.

## The Aurora Guide

The help pages at `/guide/` are built by `build.py` from the articles in `guide/articles/*.md`
(the format is described at the top of `guide/guidebuild.py`). `npm test` checks every link,
picture and mark in the built guide.

The pictures come from a real Aurora with demo files. After the app changes, take them again:

```
guide/make-shots.sh        # needs Go, ffmpeg, Python 3 and Node with Playwright
python3 build.py
```

Each picture and the buttons marked on it are listed in `guide/shots.json`; marks are found by
their selector, so the arrows follow the buttons when the layout moves.

## Server API

| Call | Body | Answer |
| --- | --- | --- |
| `GET /api/license/pubkey` | | `{publicKey}` Ed25519, base64 |
| `GET /api/license/status` | | `{onSale}` |
| `POST /api/license/activate` | `{key, server, name, version, move}` | `{token, license}` or `{error, message}` |
| `POST /api/license/deactivate` | `{key, server}` | `{ok}` |
| `GET /api/license/claim?session_id=` | | `{key, email, license}` |

Errors: `bad_key`, `unknown_key`, `in_use` (send `move: true` to take the key over),
`too_many_moves`, `expired`, `revoked`. `message` is written for the person to read.
