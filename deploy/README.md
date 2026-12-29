# Free hosting

| Part | Host |
|---|---|
| Website | Vercel |
| API | Render |
| Database | Neon |
| Nightly backup | GitHub, in a private repo |

Passwords and keys only go into these sites, never into this repo.

## 1. Neon

Make a project: **Postgres 18**, region **Singapore**. Press **Connect** and copy
the connection string.

## 2. Settings

```powershell
node C:\Project\passion\zakiverse-api\deploy\settings.mjs
```

It asks for the connection string, both addresses and the emails that may sign
in, and saves three files in `deploy/settings/`. An address can still change: run
it again and paste again.

## 3. Backups

1. Make a **private** repo `zakiverse-backups` with the files of `backup-repo/`.
2. **Settings > Secrets and variables > Actions > New repository secret**: name
   `DATABASE_URL`, value from `database-url.txt`.
3. To start with the cards and packs of another database, put its dump on the
   branch `backups` as `zakiverse-DATE.dump` and run **Restore** (below).

## 4. Render

**New > Web Service**, repo `zakiverse-api`:

| Setting | Value |
|---|---|
| Language | Docker |
| Branch | main |
| Region | Singapore |
| Instance type | Free |
| Environment variables | **Add from .env**, paste `render.env` |
| Health check path (Advanced) | `/health` |

`https://YOUR-NAME.onrender.com/health` answers when it runs.

## 5. Vercel

Import `zakiverse-gg` and paste `vercel.env` in the first box under
**Environment Variables**. Then add the website address in Firebase:
**Authentication > Settings > Authorized domains**.

## 6. Keep the API awake

Render stops a free API after 15 quiet minutes. On https://uptimerobot.com add an
HTTP monitor for `https://YOUR-NAME.onrender.com/health`, every 5 minutes. It also
sends an email when the API is down. Never use `/health/ready`: that one wakes the
database, which has about 400 free hours a month.

## New cards and packs

Make them in the local game first. This shows what the live game does not have yet:

```powershell
go run ./cmd/contentsync
```

It prints a code. `go run ./cmd/contentsync -send CODE` sends exactly what was
shown, or nothing when something changed since. Run **Backup** first. Players are
never touched, and what only exists in the live game stays there.

## Later

| To | Do |
|---|---|
| Update the game | Push to main, both hosts do the rest |
| Let a friend in | Render > Environment > `LOGIN_EMAIL_WHITELIST` |
| Back up now | `zakiverse-backups` > Actions > Backup > Run workflow |
| Put a backup back | Actions > Restore > Run workflow, then Render > Manual Deploy |
| See what went wrong | Render > Logs |
| See the hours left | Neon > Usage |

The backup runs at about 4 AM Bangkok time. Every backup is test-restored and the
last 30 are kept. GitHub sends an email when one fails. Restore first saves what is
there as `before-restore-DATE.dump`.
