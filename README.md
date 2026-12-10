# Balance (doibani clone for personal testing)

A full-stack personal & couple finance app replicating **doibani**, structured with a Go + MongoDB backend (`server/`) and a native SwiftUI iOS frontend (`client/`).

## Features
- **Single & Couple Modes**: Individual budget or shared couple household with partner invite codes.
- **Monthly 50/30/20 Planning (`Acasă`)**:
  - Partner incomes with **Planificat vs Realizat** (`Avans`, `Lichidare`, `Salariu`, `Bonuri de masă`).
  - **Vezi calculul**: 50/30/20 targets, meal vouchers breakdown, and automatic **Couple Settlement (`Decontare`)** showing who owes whom.
  - Real-time **Bugetul nostru** donut chart.
  - Collapsible partner expense planning with recurring/one-time expenses, partial/full payments, and one-tap completion.
  - Month rollover button to copy recurring items to the next month.
- **Balance Sheet & Goals (`Bilanț`)**:
  - **Banii mei**: Savings goals (Emergency Fund, Apartment Downpayment, etc.) with auto-calculated monthly required savings + Assets/Investments.
  - **Credite**: Loan tracking where paying an installment automatically lowers remaining balance and logs a transaction.
  - **Asigurări**: Insurance policies & renewal tracking.
- **Transactions (`Istoric`)**: Unified ledger with search, category filters, manual entry, CSV import, and simulated Open Banking sync.
- **Statistics (`Statistici`)**: **CoupleScore** (0–100 financial health), dual Planned vs Actual donuts, 50/30/20 progress bars, and previous months history.
- **Bilingual**: Română & English.

---

## 1. Local Sandbox (1 Command)

Start MongoDB 7 + the Go API server (with `air` hot reload) on `http://localhost:8080`:

```bash
docker compose up --build
```
*(Or `make up`)*

Health check:
```bash
curl http://localhost:8080/health
```

Optional MongoDB web UI (`http://localhost:8081`):
```bash
docker compose --profile tools up --build
```

---

## 2. Running the iOS Swift App (`client/`)

1. Open `client/Balance.xcodeproj` in **Xcode** (iOS 17+ Simulator or physical iPhone).
2. Press **Run (`Cmd+R`)**.
3. Tap **"Intră instant în Cont Demo (Alex & Andreea)"** to create a seeded couple household immediately.
4. For testing against your local Docker sandbox from Simulator, the default Server URL `http://localhost:8080` works out of the box. When testing on a physical iPhone over Wi-Fi, set the Server URL (on the Login or Settings screen) to `http://<YOUR_MAC_LOCAL_IP>:8080`, or point it to your live Render URL.

---

## 3. Free Cloud Deployment (Database + Go Server)

### Free Database: MongoDB Atlas (M0 Free Tier — 512 MB, no credit card)
1. Create a free account at [mongodb.com/atlas](https://www.mongodb.com/atlas).
2. Create an **M0 Free** cluster (select AWS/GCP Frankfurt or nearest EU region).
3. Under **Database Access**, create a database user + password.
4. Under **Network Access**, allow `0.0.0.0/0` (required for Render dynamic IPs).
5. Copy the connection string (`mongodb+srv://...`) — this is your `MONGO_URI`.

### Free Go Server: Render (Free Web Service — no credit card)
This repo includes a ready-to-use [`render.yaml`](render.yaml) Blueprint using [`docker/server.Dockerfile`](docker/server.Dockerfile).
1. Create a free account at [render.com](https://render.com) and connect your GitHub account.
2. Click **New + → Blueprint** and select `mineamihai2001/balance`.
3. Paste your MongoDB Atlas connection string into the `MONGO_URI` prompt (`JWT_SECRET` is auto-generated).
4. Deploy! Once live (e.g. `https://balance-server.onrender.com`), enter that URL in the iOS app's **Server Backend URL** field (Login or Settings) so your iPhone works anywhere.

*(Note: Render free web services spin down after 15 minutes of inactivity and take ~30–50s on the first cold request. You can optionally set up a free ping every 10 minutes on `/health` via cron-job.org to keep it warm.)*
