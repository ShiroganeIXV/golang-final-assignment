# Deploy Sách Việt: Neon + Render + Vercel

Reviewed on 5 December 2026. Commands marked PowerShell are for Windows 11. Replace example service names and domains with the URLs assigned to your accounts. This guide describes deployment; it does not claim that live services have already been created.

## 1. Understand what runs where

| Component | Hosting | Responsibility | Public address example |
| --- | --- | --- | --- |
| React/Vite client | Vercel | Serve the browser app | `https://sachviet.vercel.app` |
| Go/Gin backend | Render Web Service | REST, Swagger, GraphQL and WebSocket on one HTTP listener | `https://sachviet-api.onrender.com` |
| PostgreSQL database | Neon | Persist accounts, catalog, carts, orders and reviews | Private connection string used by Go |

The browser calls Render directly. Only the backend connects to Neon. CORS allows the frontend origin to read API responses; JWT still controls authentication and authorization.

The original frontend used `/api` and the current page's host for WebSockets. This works with the Vite development proxy, but a built static site has no such proxy. This branch adds `VITE_API_ORIGIN` for API calls, documentation links and the WebSocket connection, reads Render's `PORT`, and provides the Vercel SPA rewrite.

## 2. Prepare the source and tools

Use the deployment-fix branch, or merge its pull request into `main` first. In the hosting dashboards, deploy the branch that actually contains these changes.

Install Git, VS Code, Go **1.26.10 or later** (the exact minimum in `backend/go.mod`), and a currently supported Node.js release compatible with Vite 8. Node **24 LTS** is the recommended choice for this guide. No local Ubuntu server or Docker installation is needed for the native Render deployment.

In PowerShell:

```powershell
git clone https://github.com/ShiroganeIXV/golang-final-assignment.git
cd golang-final-assignment
git switch fix/cloud-deployment-cors
go version
node --version
npm --version
```

If the fixes have already been merged, use `git switch main` and `git pull` instead.

## 3. Create and connect the Neon database

1. Sign in at [Neon](https://console.neon.tech/) and create a project, for example `sachviet-assignment`.
2. Choose a region close to the Render service. Singapore is a sensible choice if both accounts offer it.
3. Select or create a database, such as `neondb`, on the branch you will use for this demo. A separate development or testing branch makes destructive experiments easier to isolate.
4. Click **Connect**. Verify the selected branch, database and role.
5. Turn **Connection pooling off** and copy the **direct** PostgreSQL connection URL. Keep it private. Copy the URL itself, without `psql`, shell quotes or other command text.
6. Keep the TLS parameters supplied by Neon, including `sslmode=require`. A typical URL has this shape:

```text
postgresql://ROLE:PASSWORD@ep-EXAMPLE.ap-southeast-1.aws.neon.tech/neondb?sslmode=require
```

For this small, single-instance assignment deployment, use the direct URL in both local commands and Render. The application already limits its pgx connection pool to 10 connections, and it runs schema migrations on startup. This keeps the setup consistent with Neon's recommendation to use direct connections for migrations.

For a later multi-instance deployment, run migrations separately through a direct connection and use the pooled URL (host contains `-pooler`) for application traffic. Do not switch integration tests to a transaction pooler: they use session-level `SET search_path`.

### Configure the local backend

From the repository root:

```powershell
Copy-Item backend/.env.example backend/.env
code backend/.env
```

Set these values in `backend/.env`:

```dotenv
DATABASE_URL=PASTE_YOUR_DIRECT_NEON_URL_HERE
JWT_SECRET=PASTE_A_RANDOM_SECRET_HERE
CORS_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
GRPC_ADDR=:9090
```

Generate a strong random secret in PowerShell:

```powershell
node -e "console.log(require('node:crypto').randomBytes(32).toString('hex'))"
```

Paste the result into `JWT_SECRET`. Do not commit `.env` or place database credentials or JWT secrets in a `VITE_` variable. Vite embeds public `VITE_` variables in the browser bundle.

`HTTP_ADDR` is optional: the fixed code chooses an explicit `HTTP_ADDR` first, otherwise `:PORT`, otherwise `:8080`. Leave `HTTP_ADDR` unset on Render so its assigned port is used.

### Create the schema and seed the assignment data

In the VS Code terminal:

```powershell
cd backend
go mod download
go run ./cmd/migrate
go run ./cmd/seed
```

**Run the seed only against a disposable assignment database or a branch you deliberately want to reset.** It truncates all 10 business tables, resets their IDs, and then inserts the catalog and demo records. It is not an incremental import and must not be part of an automatic build or startup command. The seeder also runs migrations, so the separate migrate command is useful for observing the two stages but is not mandatory.

Keep the working directory as `backend`: the seeder reads `seed/data/books.csv` and `seed/data/categories.csv` relative to this directory. It prints counts for every business table when finished. Time depends on network and Neon startup latency; do not assume the README's timing will match your machine.

If Neon already contains the complete dataset, skip the seed and verify the counts instead.

### Check the data in Neon

In Neon **SQL Editor**, select the same branch and database, then run:

```sql
SELECT 'users' AS table_name, count(*) AS records FROM users
UNION ALL SELECT 'authors', count(*) FROM authors
UNION ALL SELECT 'categories', count(*) FROM categories
UNION ALL SELECT 'books', count(*) FROM books
UNION ALL SELECT 'book_authors', count(*) FROM book_authors
UNION ALL SELECT 'book_categories', count(*) FROM book_categories
UNION ALL SELECT 'reviews', count(*) FROM reviews
UNION ALL SELECT 'orders', count(*) FROM orders
UNION ALL SELECT 'order_items', count(*) FROM order_items
UNION ALL SELECT 'cart_items', count(*) FROM cart_items
ORDER BY table_name;
```

The CSV has 10,000 books and 22 categories. With the default flags the seeder targets 1,502 users, 12,000 orders and 30,000 reviews. Save the actual database results as submission evidence; source code or a README table alone does not prove that your cloud database contains these records.

Inspect some catalog rows:

```sql
SELECT id, title, isbn13, cover_url, price, stock
FROM books ORDER BY id LIMIT 10;
```

For routine database work:

| Task | Recommended action |
| --- | --- |
| Inspect records | Neon Tables or SQL Editor; use `SELECT` first |
| Inspect field definitions | `docs/dac-ta-du-lieu.html` and `backend/migrations/001_init.sql` |
| Change data through the app | Use the backend API/admin interface so business validation runs |
| Change the schema | Add a new numbered migration; do not edit an already-applied migration |
| Test a destructive change | Create a Neon branch first and point only the test environment to it |
| Back up or export | Use `pg_dump` with the direct connection URL |

The backend tracks applied migration filenames in `schema_migrations`. If a migration has already run, editing that same SQL file does not rerun it. The server applies pending migrations at startup; its normal startup does **not** seed or truncate data.

## 4. Verify locally before publishing

In the backend terminal:

```powershell
go test ./...
go run ./cmd/server
```

Open `http://localhost:8080/api/health`, `/swagger` and `/graphql`. Health should return HTTP 200 with the database reported as `ok`.

In a second terminal, from the repository root:

```powershell
cd frontend
npm ci
npm run build
npm run dev
```

Open `http://localhost:5173`. Leave `VITE_API_ORIGIN` empty locally to use Vite's proxy. `BACKEND_URL` changes the **development proxy** only; it does not configure the deployed client.

To exercise the same cross-origin architecture as production locally, stop the frontend, then run:

```powershell
$env:VITE_API_ORIGIN = 'http://localhost:8080'
npm run dev
```

Now browser API requests go directly from port 5173 to 8080, so the backend's CORS allowlist is exercised. Confirm the exact frontend origin is in `CORS_ORIGINS`. To restore proxy mode later, stop Vite and run `Remove-Item Env:VITE_API_ORIGIN`, then restart it.

For Postgres integration tests, use a separate test database/Neon branch, put its **direct** URL in `TEST_DATABASE_URL` in your terminal, and rerun the tests. Those tests are skipped when the variable is absent; a normal `go test` result without it does not verify Postgres integration. Do not use a production database for test runs.

## 5. Deploy the Go backend on Render

1. Sign in at [Render](https://dashboard.render.com/).
2. Choose **New → Web Service** and connect GitHub.
3. Select `ShiroganeIXV/golang-final-assignment`.
4. Enter these project-specific settings:

| Render field | Value |
| --- | --- |
| Branch | `main` after merging the fixes, or `fix/cloud-deployment-cors` |
| Root Directory | `backend` |
| Language / Runtime | `Go` |
| Build Command | `go build -tags netgo -ldflags '-s -w' -o bin/server ./cmd/server` |
| Start Command | `./bin/server` |
| Health Check Path | `/api/health` |
| Region | Near your Neon database |

These commands run relative to `backend`; do not prefix them with another `cd backend`. Render's native Go runtime tracks the latest stable Go version. Confirm the build log uses at least Go 1.26.10. Use a Docker runtime if exact Go-version pinning becomes necessary.

5. Add environment variables:

| Key | Value |
| --- | --- |
| `DATABASE_URL` | Your private direct Neon URL |
| `JWT_SECRET` | The random secret generated earlier |
| `CORS_ORIGINS` | Start with `http://localhost:5173,http://127.0.0.1:5173`; add the real production frontend URL in step 7 |
| `GRPC_ADDR` | `:9090` |

Do not add `HTTP_ADDR` for this guide. Render supplies `PORT` and the fixed server binds to it on all interfaces. The gRPC listener still runs separately on port 9090, but this is not a second public port; see step 9.

6. Choose a plan and click **Deploy Web Service**. Review current plan limitations before choosing; free services can suspend when idle, so warm the backend before recording your demo.
7. Wait for a successful build and healthy status. Copy the assigned origin, for example `https://sachviet-api.onrender.com`.
8. Open these backend URLs directly:

```text
https://YOUR-API.onrender.com/api/health
https://YOUR-API.onrender.com/api/books?pageSize=2
https://YOUR-API.onrender.com/swagger
https://YOUR-API.onrender.com/graphql
```

If health fails, inspect Render logs and `DATABASE_URL` before investigating the browser. A failing database connection or a 502/503 from the host can appear as a CORS error because the intermediary's error response lacks CORS headers.

## 6. Deploy the frontend on Vercel

1. Sign in at [Vercel](https://vercel.com/) and choose **Add New → Project**.
2. Import the **same** GitHub repository. A monorepo can be deployed as two independent projects by choosing a different root directory on each host.
3. Use these settings:

| Vercel field | Value |
| --- | --- |
| Production branch | The branch containing the fixes, normally `main` after merge |
| Root Directory | `frontend` |
| Framework Preset | `Vite` |
| Install Command | `npm ci` |
| Build Command | `npm run build` |
| Output Directory | `dist` |
| Node.js Version | `24.x` |

4. Add the following environment variable for **Production**. Also add it to Preview if you intend to test preview deployments:

```dotenv
VITE_API_ORIGIN=https://YOUR-API.onrender.com
```

Use the backend **origin only**: no `/api`, no `/graphql`, no trailing route. Do not use `localhost`, the Neon URL, or the frontend URL here. A trailing slash is tolerated by the helper but is unnecessary.

5. Deploy and copy the stable production URL, for example `https://sachviet.vercel.app`.
6. The supplied `frontend/vercel.json` rewrites client routes to `index.html`, so refreshing `/sach/1` or `/dang-nhap` works with React Router. API traffic goes straight to Render through `VITE_API_ORIGIN`; it is not handled by this rewrite.

Changing a `VITE_` variable requires a **new frontend build/deployment**. Changing a Render variable requires restarting or redeploying the backend.

## 7. Complete CORS and WebSocket configuration

In Render, replace `CORS_ORIGINS` with your actual comma-separated allowed origins:

```dotenv
CORS_ORIGINS=https://sachviet.vercel.app,http://localhost:5173,http://127.0.0.1:5173
```

Use your own assigned hostname, save the change and redeploy/restart. Each entry is a full **origin**: scheme + hostname + port if non-default. It has no path and no trailing slash. In the browser, run `location.origin` in Developer Tools → Console to see the exact value to add.

| Correct | Incorrect |
| --- | --- |
| `https://sachviet.vercel.app` | `sachviet.vercel.app` |
| `http://localhost:5173` | `http://localhost:5173/` |
| `https://shop.yourdomain.com` | `https://shop.yourdomain.com/sach` |
| Separate exact production and preview URLs | `https://*.vercel.app` or `*` |

Vercel preview URLs can differ from the stable production URL. Add only exact preview origins you deliberately use, and configure the Preview environment's `VITE_API_ORIGIN` too. A custom domain such as `www.yourdomain.com` is another origin and must be added separately.

The Gin middleware is installed before authentication and route registration. It allows `Authorization` and `Content-Type`, answers permitted `OPTIONS` preflights with 204, and adds the allowed origin to actual responses, including a 401. Authentication uses Bearer tokens, so the client does not need `credentials: 'include'` and the server does not enable cross-site cookie credentials. Do not use `mode: 'no-cors'`: it prevents JavaScript from reading the response and does not fix authentication.

WebSocket handshakes use an `Origin` check rather than normal fetch CORS preflight. The same `CORS_ORIGINS` list is passed to the hub. The frontend builds `wss://YOUR-API.onrender.com/ws` from the HTTPS API origin, so it reaches the Go backend rather than trying the static frontend host. The fix also accepts an HTTPS same-host Origin when Render terminates TLS before forwarding the request internally over HTTP.

### Test preflight in PowerShell

```powershell
curl.exe -i -X OPTIONS 'https://YOUR-API.onrender.com/api/auth/login' -H 'Origin: https://YOUR-FRONTEND.vercel.app' -H 'Access-Control-Request-Method: POST' -H 'Access-Control-Request-Headers: content-type,authorization'
```

Expected: 204; `Access-Control-Allow-Origin` equals the exact frontend origin; allowed headers include `Authorization` and `Content-Type`. Header names are case-insensitive. Repeat with an unapproved Origin: it should be denied, normally with 403 and no allow-origin header.

Then test a real response:

```powershell
curl.exe -i 'https://YOUR-API.onrender.com/api/health' -H 'Origin: https://YOUR-FRONTEND.vercel.app'
```

Expected: 200 with JSON and the same allow-origin header. Opening an API URL in a tab or using Postman alone does not test browser CORS.

## 8. Run a complete browser smoke test

1. Open the production frontend and Developer Tools → Network.
2. Browse and search books. Requests should target `https://YOUR-API.onrender.com/api/...` and return JSON.
3. Register a customer and log in. Confirm `/api/me` works with the Bearer token.
4. Add a book to the cart and place an order. Refresh to verify persistence in Neon.
5. In another browser/profile, sign in to the seeded demo admin account (`admin@sachviet.vn` / `Admin@123`) and update that order's status. These are public demo credentials from the repository; use only a disposable demo database, never a real shop or personal customer records.
6. Confirm the first browser receives the status change without refreshing. Network → WS should show a successful 101 handshake to Render and incoming frames.
7. Refresh a deep frontend route, for example `/sach/1`, to verify the SPA rewrite.
8. Open the footer's REST and GraphQL links and confirm they reach the backend.
9. Recheck Neon table counts and save screenshots for the assignment.

To run the repository's Playwright scenarios against a **disposable demo deployment**, set both origins in the frontend terminal. The tests create orders and add/update/delete a test book, so use demo data only:

```powershell
$env:E2E_BASE_URL = 'https://YOUR-FRONTEND.vercel.app'
$env:E2E_API_ORIGIN = 'https://YOUR-API.onrender.com'
npx playwright install chromium
npx playwright test
```

`E2E_BASE_URL` selects the site under test. `E2E_API_ORIGIN` directs the tests' API setup requests to the separately hosted backend; it does not replace the frontend build variable `VITE_API_ORIGIN`.

### Troubleshooting by symptom

| Symptom | Check |
| --- | --- |
| `/api/books` goes to Vercel and returns HTML or 404 | Missing/wrong `VITE_API_ORIGIN` at build time; set it and rebuild |
| `Unexpected token '<'` while parsing JSON | An HTML frontend/error page was returned; inspect the request URL and response |
| Preflight 403 | Exact browser origin missing from Render `CORS_ORIGINS`; no trailing slash; redeploy backend |
| 401 with valid CORS headers | Missing, expired or invalid JWT; log in again, especially after changing `JWT_SECRET` |
| 403 with valid CORS headers and JSON | Role/authorization failure; a customer cannot call admin routes |
| OPTIONS succeeds but actual request is 500 | Backend/application/database error; read Render logs |
| OPTIONS returns 502/503 or redirects unexpectedly | Backend health, sleep/startup, host URL or upstream routing; first open `/api/health` directly |
| WebSocket points to the Vercel host | Old frontend bundle or missing `VITE_API_ORIGIN`; rebuild |
| WebSocket 403 at the correct Render host | Its Origin is missing from the hub's shared allowlist |
| HTTPS page tries `http://` or `ws://` | Set the production API origin to HTTPS; the helper chooses WSS |
| Refreshing `/sach/1` returns platform 404 | Ensure `vercel.json` is inside the deployed `frontend` root |
| Seed cannot find the CSV | Run from `backend`, or pass `-data` with the correct path |
| Neon connection rejected | Correct role/password/branch/database; copy a fresh URL and keep TLS parameters |
| A new migration does not run | Use a new filename; already-applied migration filenames are tracked |

## 9. Understand the gRPC deployment boundary

The Go process starts HTTP and gRPC on separate listeners. Render routes public web-service traffic to **one HTTP port**. Publishing the REST API does not make `YOUR-API.onrender.com:9090` publicly accessible. Render's current documentation also describes a lack of native external gRPC support; internal private-network use is a different case.

Demonstrate the existing gRPC implementation locally while the backend is running:

```powershell
cd backend
go run ./cmd/grpc-client -q 'harry potter'
go run ./cmd/grpc-client -email admin@sachviet.vn -password 'Admin@123' -watch 30s
```

Place an order during the streaming test. The client uses insecure gRPC transport for local/private use. For public gRPC, deploy a separate appropriate service or gateway with TLS and adjust the client credentials. Do not expose the current insecure port directly to the public internet. An additional AWS/GCP/Azure deployment is separately listed in the advanced rubric; using Neon on AWS does not mean the Go backend itself is deployed there.

## 10. Add a custom domain if pursuing that advanced item

1. Use a domain you own. In Vercel Project → Settings → Domains, add the chosen frontend hostname and apply the exact DNS records Vercel displays at your DNS provider.
2. Wait for verification and HTTPS issuance.
3. Add the new frontend origin to Render `CORS_ORIGINS` and redeploy the backend.
4. If also adding a backend hostname, add it under Render Custom Domains, apply Render's shown DNS records, wait for TLS, then set `VITE_API_ORIGIN=https://api.YOURDOMAIN` and rebuild the frontend.
5. Repeat login, preflight, deep-link and WebSocket checks using the custom domains.

The provider-assigned `vercel.app` and `onrender.com` addresses demonstrate online deployment. For the separate rubric item about pointing a domain, an owned/custom domain is the clearest evidence.

## 11. Prepare the submission

Put the live frontend, backend health, Swagger and GraphQL URLs in the README after successful deployment. Include the ERD/use-case diagrams and field specification, actual SQL row counts, and test results that distinguish executed tests from skipped database tests.

Record a product demonstration with microphone/camera as requested. Show the deployed app, Neon data counts, JWT-protected routes, Swagger, GraphQL, real-time order updates, gRPC and tests. Upload the video to Google Drive with public/link access as required and test the viewer link in a signed-out/private browser. GitHub source alone does not replace the demonstration deliverable.

## Official references

- [Render Go deployment](https://render.com/docs/deploy-go-nethttp)
- [Render web-service ports and public routing](https://render.com/docs/web-services)
- [Render supported languages and Go versions](https://render.com/docs/language-support)
- [Render WebSockets](https://render.com/docs/websocket)
- [Render's external gRPC caveat](https://render.com/docs/deploy-temporal#external-access-to-your-temporal-cluster)
- [Render free-service limits](https://render.com/docs/free)
- [Neon connections](https://neon.com/docs/get-started/connect-neon)
- [Neon pooling and when to use direct connections](https://neon.com/docs/connect/connection-pooling)
- [Vite environment variables](https://vite.dev/guide/env-and-mode)
- [Vite on Vercel, including SPA rewrites](https://vercel.com/docs/frameworks/frontend/vite)
- [Vercel custom domains](https://vercel.com/docs/domains/working-with-domains/add-a-domain)
- [Render custom domains](https://render.com/docs/custom-domains)
