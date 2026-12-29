// Writes the settings for Render and Vercel to deploy/settings/, ready to paste.
// Run it again after a change: node deploy/settings.mjs. It keeps the keys.
import { createECDH, randomBytes } from "node:crypto"
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs"
import { dirname, join } from "node:path"
import { createInterface } from "node:readline/promises"
import { fileURLToPath } from "node:url"

const here = dirname(fileURLToPath(import.meta.url))
const out = join(here, "settings")
const renderFile = join(out, "render.env")
const webEnv = join(here, "../../zakiverse-gg/.env")
const webApp = join(here, "../../.claude/local/web.json")
const firebase = join(here, "../config_file/firebase.json")

const parse = (path) => existsSync(path)
  ? Object.fromEntries(readFileSync(path, "utf8").split(/\r?\n/).filter((line) => /^\w+=/.test(line)).map((line) => [ line.slice(0, line.indexOf("=")), line.slice(line.indexOf("=") + 1) ]))
  : {}
const old = parse(renderFile)
const web = parse(webEnv)
// What the local launcher uses for the values that .env leaves empty
const app = existsSync(webApp) ? JSON.parse(readFileSync(webApp, "utf8")) : {}
const firebaseWeb = {
  NEXT_PUBLIC_FIREBASE_API_KEY:     web.NEXT_PUBLIC_FIREBASE_API_KEY || app.apiKey,
  NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN: web.NEXT_PUBLIC_FIREBASE_AUTH_DOMAIN || app.authDomain,
  NEXT_PUBLIC_FIREBASE_PROJECT_ID:  web.NEXT_PUBLIC_FIREBASE_PROJECT_ID || app.projectId,
  NEXT_PUBLIC_FIREBASE_APP_ID:      web.NEXT_PUBLIC_FIREBASE_APP_ID || app.appId,
  FIREBASE_CLIENT_EMAIL:            web.FIREBASE_CLIENT_EMAIL,
  FIREBASE_PRIVATE_KEY:             web.FIREBASE_PRIVATE_KEY,
}
const missing = Object.keys(firebaseWeb).filter((key) => !firebaseWeb[key])

if (!existsSync(firebase)) throw new Error(`Missing ${firebase}`)
if (missing.length > 0) throw new Error(`Missing in ${webEnv}: ${missing.join(", ")}`)

const reader = createInterface({ input: process.stdin, output: process.stdout })
const lines = reader[Symbol.asyncIterator]()

async function ask(text, before, clean) {
  for (;;) {
    process.stdout.write(`${text}${before ? " (Enter keeps the last one)" : ""}: `)

    const { value, done } = await lines.next()

    if (done) throw new Error("Stopped, nothing is saved")

    const answer = clean(value.trim() || before || "")

    if (answer) return answer

    console.log("That does not look right.")
  }
}

const url = (text) => /^https:\/\/[^/\s]+\/?$/.test(text) && text.replace(/\/$/, "")
const oldDatabase = old.DATABASE_HOST && `postgresql://${encodeURIComponent(old.DATABASE_USERNAME)}:${encodeURIComponent(old.DATABASE_PASSWORD)}@${old.DATABASE_HOST}/${old.DATABASE_NAME}?sslmode=require`
const database = await ask("Neon connection string", oldDatabase, (text) => {
  const link = /postgres(ql)?:\/\/[^\s'"]+/.exec(text)?.[0]

  // The pooled address breaks migrations and backups.
  return link && URL.canParse(link) && new URL(link).password && link.replace("-pooler.", ".")
})
const site = await ask("Website address, like https://zakiverse.vercel.app", old.BACKOFFICE_URL, url)
const api = await ask("API address, like https://zakiverse-api.onrender.com", old.BASE_URL, url)
const emails = await ask("Google emails that may sign in, with a comma between them", old.LOGIN_EMAIL_WHITELIST, (text) => {
  const all = text.split(",").map((email) => email.trim()).filter(Boolean)

  return all.length > 0 && all.every((email) => /^\S+@\S+\.\S+$/.test(email)) && all.join(",")
})

reader.close()

const push = createECDH("prime256v1")

push.generateKeys()

const { hostname, port, pathname, username, password } = new URL(database)
const render = {
  DEPLOY_MODE:                 "production",
  LOG_MODE:                    "production",
  TIMEZONE:                    "Asia/Bangkok",
  BASE_URL:                    api,
  CORS_ALLOW_ORIGINS:          site,
  BACKOFFICE_URL:              site,
  ENABLE_DOCS:                 "false",
  SYSTEM_SERVICE_KEY:          old.SYSTEM_SERVICE_KEY ?? randomBytes(32).toString("hex"),
  JWT_SECRET:                  old.JWT_SECRET ?? randomBytes(32).toString("hex"),
  DATABASE_HOST:               hostname,
  DATABASE_PORT:               port || "5432",
  DATABASE_NAME:               decodeURIComponent(pathname.slice(1)),
  DATABASE_USERNAME:           decodeURIComponent(username),
  DATABASE_PASSWORD:           decodeURIComponent(password),
  DATABASE_SSL_MODE:           "require",
  DB_MAX_OPEN_CONNECTION:      "10",
  DB_MAX_IDLE_CONNECTION:      "3",
  // Minutes. Neon sleeps after 5 and drops what is still connected.
  DB_MAX_CONNECTION_IDLE_TIME: "2",
  FIREBASE_CREDENTIAL_JSON:    readFileSync(firebase).toString("base64"),
  LOGIN_EMAIL_WHITELIST:       emails,
  WEB_PUSH_PUBLIC_KEY:         old.WEB_PUSH_PUBLIC_KEY ?? push.getPublicKey("base64url"),
  WEB_PUSH_PRIVATE_KEY:        old.WEB_PUSH_PRIVATE_KEY ?? Buffer.from(push.getPrivateKey("hex").padStart(64, "0"), "hex").toString("base64url"),
}
const vercel = {
  ...firebaseWeb,
  MAIN_URL:            site,
  API_URL:             api,
  NEXT_PUBLIC_API_URL: api,
  SYSTEM_SERVICE_KEY:  render.SYSTEM_SERVICE_KEY,
}
const save = (name, text) => writeFileSync(join(out, name), text, { mode: 0o600 })
const toEnv = (values) => Object.entries(values).map(([ key, value ]) => `${key}=${value}\n`).join("")

mkdirSync(out, { recursive: true })
save("render.env", toEnv(render))
save("vercel.env", toEnv(vercel))
save("database-url.txt", database)
console.log(`\nSaved in ${out}:\n  render.env        paste into Render\n  vercel.env        paste into Vercel\n  database-url.txt  the DATABASE_URL secret of the backup repo\nThey hold passwords: do not share them.`)
