# Callcap admin

Browser admin for Callcap, based on [satnaing/shadcn-admin](https://github.com/satnaing/shadcn-admin) (MIT).

The SPA talks to the Callcap JSON API with an operator Bearer token. Start the API first, then this app.

## Run locally

From `admin/`:

```powershell
if (!(Test-Path .env)) { Copy-Item .env.example .env }
npx pnpm@12.23.0 install
npx pnpm@12.23.0 dev
```

Open [http://127.0.0.1:5173](http://127.0.0.1:5173) and click **Admin demo** or **Reader demo**. This creates a disposable operator credential for the local API; the endpoint is disabled outside `APP_ENV=local`.

`VITE_API_URL` defaults to `http://127.0.0.1:8000`. The API must allow this origin through `ADMIN_ORIGINS`.

## Build

```powershell
npx pnpm@12.23.0 build
npx pnpm@12.23.0 preview
```

Preview listens on `http://127.0.0.1:4173`.
