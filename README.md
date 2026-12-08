# LanzyMart

Mobile-friendly product lookup and ordering site for Lanzy supermarket, powered by `lanzy-products-IMPORT-READY.csv`.

## Features

- Search products by **name** or **barcode**
- **Scan barcodes** with the phone camera
- Build an order and send it to the store **WhatsApp** (name, phone, delivery location, expected datetime required)
- **Admin CRUD** for products (stored in the browser via `localStorage`)
- **English / Arabic** language toggle with RTL
- **Light / Dark** theme toggle
- Deployable to **GitHub Pages** (free for public repos; private repos need GitHub Pro)

## Quick start

```bash
npm install
npm run dev
```

Open the local URL Vite prints (usually `http://localhost:5173`).

## Configure before go-live

Edit `src/config.ts`:

| Setting | Purpose |
| --- | --- |
| `whatsappNumber` | Store WhatsApp in international format, no `+` (example: `2010XXXXXXXX`) |
| `adminPassword` | Password for the Admin page |
| `currency` | Price label (default `EGP`) |

The order page shows a warning until `whatsappNumber` is changed from the placeholder.

Production base path for GitHub Pages is set by the deploy workflow (`VITE_BASE=/LanzyMartOnlineShop/`). Local `npm run build` / `preview` use `/` unless you set `VITE_BASE` yourself.

## Deploy to GitHub Pages

1. Push this project to a GitHub repository.
2. In the repo: **Settings → Pages → Build and deployment → Source: GitHub Actions**.
   - If the repo is **private**, Pages requires **GitHub Pro** (or make the repo public).
3. Push to `main`/`master`, or run the **Deploy to GitHub Pages** workflow from the Actions tab.
4. After a successful deploy, the site is at: [https://ahmedal-naggar.github.io/LanzyMartOnlineShop/](https://ahmedal-naggar.github.io/LanzyMartOnlineShop/)

### If deploy fails with “Failed to create deployment (status: 404)”

GitHub Pages is not enabled for this repository yet (`has_pages` is false). Open **Settings → Pages**, set **Source** to **GitHub Actions**, save, then re-run the workflow. A private repo without Pro cannot host Pages until it is public or upgraded.

## Data notes

- `npm run convert-csv` turns the CSV into `public/products.json` (also runs before `dev` / `build`).
- Admin create/update/delete changes are **local to each browser** (GitHub Pages has no server database). Use **Reset to CSV catalog** in Admin to clear local overrides.
- Current CSV names are mostly Arabic; English names show when present.

## Scripts

| Command | Description |
| --- | --- |
| `npm run dev` | Convert CSV + start Vite |
| `npm run build` | Convert CSV + production build |
| `npm run preview` | Preview the production build |
| `npm run convert-csv` | Rebuild `public/products.json` only |
