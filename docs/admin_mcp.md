# Admin MCP server

`/mcp` lets an AI client such as Claude call the admin API (`/v1/admin/*`) **as the admin who connected it**. The API checks every call. This is where admins create, update and delete; the admin site only shows the data. The tools live in `core/adminmcp`.

## Turn it on

| Setting | |
|---|---|
| `BACKOFFICE_URL` | Origin of zakiverse-gg, e.g. `http://localhost:9999`. **Empty turns `/mcp` off** (404). |

The tables come from the migrations: `make apply`, or `make apply-existing` once on a database created before migrations existed.

## Connect Claude

1. Add the server:
   - Claude Code in this repo: `.mcp.json` already points at `http://localhost:8080/mcp`. Start the API, then run `/mcp` and choose to authenticate.
   - Claude Code elsewhere: `claude mcp add --transport http zakiverse-admin https://<api host>/mcp`
   - claude.ai and Claude Desktop: add a custom connector with `https://<api host>/mcp`. The API must be reachable from the internet over HTTPS.
2. The browser opens the dashboard's **Connect AI** page (`/admin/connect-mcp`). Log in if asked, check the account and client shown, and click **Connect**.
3. The same page lists your connections and disconnects them.

Who can connect: roles with the permissions for `/v1/admin/mcp/*`. `super_admin` has them all.

## Tools

| Tool | Does |
|---|---|
| `search_admin_routes` | Finds routes by words, matching domain, summary, path and request field names. An empty query lists the domains. |
| `describe_admin_route` | Shows one route's params, JSON body, response payload and error codes. |
| `admin_read` | Calls a GET route. `fields` (e.g. `["name","rarity"]`) keeps only those keys of each item; `id` is always kept. |
| `admin_prepare_changes` | Step 1 of a change: takes 1 to 25 POST, PUT or DELETE calls, saves nothing, and returns what would change with a `change_id`. |
| `admin_save_changes` | Step 2: saves what was prepared, by `change_id`. Keep Claude's confirmation on for this one. |

- The route list is the `docs/openapi.json` built into the binary, so a new route appears once the API is rebuilt and restarted.
- `go run ./cmd/mcproutes <words>` runs the same search locally.
- `/v1/admin/mcp/*` is hidden on purpose: an AI must never approve or manage its own connection.
- Every reply starts with its environment, e.g. `[development (localhost:8080)] HTTP 200 GET /v1/admin/card`.
- A reply is capped at about 60 KB. Whole items are dropped from the end first, then long text is shortened, and `mcp_note` says what was left out.

## Changing data

1. `admin_prepare_changes` reads each item, checks the body's field names, and returns the old and new values. The call is kept in `mcp_pending_change` for one hour.
2. The AI shows this to the admin and waits.
3. `admin_save_changes` runs the kept calls in order. A `change_id` works once and only for the admin it was made for.

- If an item was edited after the preview, nothing is saved.
- If one call fails, the rest are not tried. The ones before it stay saved: the calls are not one transaction.
- The server cannot tell whether the admin really agreed. It only guarantees that a preview came first. Claude's own confirmation on `admin_save_changes` is the second lock.

## Change history

Every saved POST, PUT and DELETE under `/v1/admin` (except connecting an AI client) adds a row to `admin_change`: who, when, the request, and the fields before and after. Read it at `GET /v1/admin/change` or on the site under **Change history**. It is written right after the change by `RecordChange` in `src/middleware`; if that fails, the change stays and the error is logged.

## Make a pack from an anime

You pick the anime. Ask for it in chat, e.g. "make a pack from Hunter x Hunter". Nothing is saved before step 5. The AI then:

1. Finds the anime on MyAnimeList (`GET /v1/admin/catalog/anime`).
2. Researches the story: its arcs, who drives them, and who comes back. `GET /v1/admin/catalog/anime/{mal_id}/pack-plan` gives a first list by popularity, but votes miss people. The number of chapters and episodes somebody appears in, from a wiki of the anime, says more.
3. Chooses the characters, and checks that each one is the right person (below).
4. **Always asks first.** Shows you the full list to check, by rarity: who goes in, a short "maybe" list, and who was left out and why. A maybe is not added unless you say so. It applies your changes and shows the list again.
5. Prepares the pack, and saves it with its missing cards once you agree (`POST /v1/admin/pack/from-anime`). The pack is in no pool, so players cannot open it yet, and it, its cards and what they give (titles, pictures, covers) show nowhere in the game. Adding it to a pool shows them.

### Who goes in

- **In:** everyone important to the story, however many that is. There is no fixed size.
- **Out:** characters of one episode, unnamed ones ("Employee"), and guests from other anime.

One request takes up to 100 cards. Create the others as cards and add them to the pack after (`POST /v1/admin/pack/{id}/cards`).

### The right person

MyAnimeList can list a one-episode character with the same name. "Shinichi Kudou" there is a man of 43, and the real one has no page of his own. Compare each name in Japanese writing with a wiki, and look at every picture. Pictures only come from the MyAnimeList data the game already uses. Somebody who has no page or picture there is left out, and named in the list.

### No guests from other anime

A pack only has characters who belong to its anime. MyAnimeList also lists guests: crossovers, collaborations and cameos. Mikuru Kobayashi, for example, is listed under Detective Conan but comes from Star Detective Precure!.

Look up each character (`GET /v1/admin/catalog/character/{mal_id}`) and read the anime they appear in:

- **Leave out** a character whose own anime is another one: they have a main role there, or appear mostly there, and are only supporting here.
- **Keep** a character from the same story or world: sequels, films, prequels and spin-offs.
- **Ask** when it is not clear.

This also goes for characters added by hand, and for each anime of a pack that mixes several.

### Rarities

The plan suggests them by MyAnimeList favorites (`src/service/catalog/suggest.go`). Raise a main character whose votes are too low. Prismatic and Legendary are for the main cast, people players love and want to pull. Somebody who matters to the story but is rarely seen, or has no face yet, like Rum in Detective Conan, is Rare at most.

| Rarity | In a 50-card pack |
|---|---|
| Prismatic | The lead with 5,000+, and up to 2 others with 20,000+ |
| Legendary | Next 4, counting a lead under 5,000 |
| Epic / Rare | Next 8 / 12 |
| Common | The rest |

A new pack also guarantees an Epic by the 10th card, a Legendary by the 50th and a Prismatic by the 100th, counted per player. Send `config.pity` to change that, or `{}` for none. `config.title` is the title for owning every card, a short nod to the anime ("Plus Ultra"); without one it is "<pack name> Master". An event pack always gives its own name. Ask the admin for the title of a new pack, and check that no combine set already has it. A change of `config` replaces all of it, so send the rates, pity and title it already has too.

A character that already has a card with the same tag reuses it and keeps its rarity. The data comes from `TENRAI_BASE_URL`.

## Pack artwork

1. The pack's name in the game is the anime's English name.
2. Find the anime's own Japanese logo yourself: its official site, a logo wiki or its fan wiki. Take a clean, large, horizontal one without a season number, and prefer the version that also has the English name in it. Use the best official one when there is no Japanese logo, and ask the admin only when none can be found.
3. Put that logo on the pack as it is: never stretch or redraw it. Only a pack that mixes several anime, such as an event pack, gets an invented name and a drawn logo: suggest **10 names**, each with a short reason, and draw nothing before the admin picks one.
4. Use the pack's current picture, the anime's poster, as the background. The file is 1000 x 1690. The poster runs down behind the logo, with no solid block under it: only its last part fades into a blurred copy of itself, and the logo gets a soft glow so thin letters stay readable. Keep the faces of the main cast above the logo, and hide any title that is printed in the poster.
5. The logo has the same place and size on every pack: centered at the bottom, every logo ends at 1405 from the top, is at most 480 high and at most about 930 wide.
6. Keep the logo and every face clear of what the game prints on the pack:
   - top left, 380 wide and 180 high: the pack ID
   - from 1430 down: the two tabs, our logo, the barcode and the small print
   - the top and bottom fifth also get darker
7. Put it on the pack in the local game, look at it on a phone size, and show the admin.
8. The file goes in `public/packs/` of the website. After the website is live with it, save its full https link on the pack: the API refuses anything else.

## After the packs: challenges and cosmetics

This starts when the admin says the packs of a round are final, not after each pack.

1. List every character in the game now, over all packs.
2. Research what fits them: famous pairs, teams, rivals, quotes and objects.
3. Suggest **challenges**, such as owning a pair or a whole group, and **cosmetics** to win with them: titles, profile pictures, frames and covers.
4. Always ask first. Show the full list: what to do, what it gives, and which characters it needs, with a short "maybe" list. Only use characters players can still get, or say which ones leave with an event.
5. Build what was agreed locally. A new look goes on a lab page first.

## How it works

OAuth 2.1, as the MCP spec asks:

- `/.well-known/oauth-protected-resource/mcp` and `/.well-known/oauth-authorization-server` describe the endpoints. An unauthenticated `/mcp` call answers 401 pointing at them.
- `POST /mcp/oauth/register`: dynamic client registration. Accepted redirect URIs are Claude's own callbacks and `http://localhost`, `127.0.0.1` or `[::1]` on any port, which may differ between registering and signing in. A client no admin approves is forgotten after 30 days; an approved one is kept. PKCE (S256) is required.
- `GET /mcp/oauth/authorize` sends the browser to `<BACKOFFICE_URL>/admin/connect-mcp?request=<id>`. The page calls `POST /v1/admin/mcp/requests/{id}/approve` and goes back to the client with a one-time code. A request lasts 10 minutes.
- `POST /mcp/oauth/token` swaps the code for an access token (1 hour) and a refresh token (30 days, rotated on every use).
- Each tool call runs in-process through the API's own router, with a 5-minute JWT minted for that admin and the system key. Auth, permissions, rate limits and the access log apply as usual.

These endpoints sit outside `/v1`, so they do not need `X-System-Key`: an AI client cannot send it.

Security:

- Codes and tokens are stored only as SHA-256 hashes, and the token endpoint's body is never logged.
- The role is read from the database on every call, so a demoted admin loses access at once.
- A connection ends when the admin disconnects it or when it goes unused for 30 days. Logging out of the dashboard does **not** end it.

## Tests

- `go test ./core/adminmcp`: every admin route fits the tools, search, describe, tool calls.
- `go test ./src/handler/mcp_server` with `MCP_OAUTH_TEST_DSN` set to a **throwaway, migrated** database: the whole connect flow. It is skipped without that variable.
