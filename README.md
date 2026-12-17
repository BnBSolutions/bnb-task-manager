# BNB Innovate · Task Manager

Aplicație internă pentru proiectele, taskurile și planificarea BNB Innovate.

**Specificația completă (TZ):** [docs/TZ.md](docs/TZ.md): roluri, ecrane, reguli de plată, notificări, arhitectură, harta codului, securitate, instalare.

- **Backend:** Go 1.26 (doar biblioteca standard + `pgx`), PostgreSQL
- **Frontend:** React 19 + TypeScript + Vite, servit de același server Go
- **Limbi:** română, rusă, engleză
- **Notificări:** bot Telegram

## Ce face

| Parte | Ce poți face |
| --- | --- |
| **Azi** | taskurile zilei, întârzierile, proiectele active, câte întrebări și propuneri așteaptă, cât au de plătit clienții |
| **Planificare** | săptămâna pe zile; tragi taskurile din „Neplanificate” pe o zi; fiecare zi arată încărcarea din 8 ore și se înroșește peste limită |
| **Proiecte** | client sau partener, țară, unul sau mai multe tipuri (site, aplicație, altceva), termen (opțional), preț, termen de plată, etapă (TZ → Producție → Postare → Testare → Predare → Mentenanță), statut |
| **Proiect** | taskuri pe etape, contract și TZ ca fișiere, plăți (avans și rest), plăți lunare (API, hosting, mentenanță), discuția cu clientul, PDF cu banii |
| **Taskuri** | durată estimată, zi planificată, termen, responsabil, comentarii, fișiere atașate; un task nefăcut până în ziua lui devine „întârziat” |
| **Clienți / parteneri** | date de contact, tipul (client, partener cu produse comune sau partener care aduce clienți), cine a adus clientul, soldul cu fiecare partener, permisiunea de notificări Telegram |
| **De răspuns** | propunerile clienților (le aprobi cu durată, zi și responsabil, sau le respingi) și întrebările lor |
| **Rapoarte** | zi / săptămână / lună: taskuri făcute, timp lucrat, întârzieri, încasări, resturi de plată; se pot printa |
| **Conturi client / partener** | adminul creează o invitație din profil; clientul își alege parola și își vede proiectele, plățile, propune taskuri și pune întrebări; partenerul își vede clienții aduși și banii din înțelegeri |

Detaliile (notificările Telegram, cum se calculează restul de plată, partenerii, întârzierile, PDF-urile) sunt în [docs/TZ.md](docs/TZ.md).

## Pornire rapidă (Docker)

```bash
cp .env.example .env        # completează ADMIN_EMAIL și ADMIN_PASSWORD
docker compose up --build
```

Deschide http://localhost:8080 și intră cu e-mailul și parola din `.env`.

## Instalare pe server

Vezi [deploy/DEPLOY.md](deploy/DEPLOY.md): VPS cu Docker, domeniu cu HTTPS automat (Caddy), backup săptămânal al bazei de date și restaurare.

## Dezvoltare

Ai nevoie de Go 1.26, Node 22 și PostgreSQL.

```bash
# backend
cd backend
DATABASE_URL=postgres://bnb:bnb@localhost:5432/bnb?sslmode=disable \
ADMIN_EMAIL=ion@example.com ADMIN_PASSWORD=change-me-please \
go run ./cmd/server

# frontend, în alt terminal (http://localhost:5173, trimite /api la :8080)
cd frontend
npm install
npm run dev
```

Teste:

```bash
cd backend && TEST_DATABASE_URL=postgres://.../bnb_test go test ./...   # ATENȚIE: baza de test e ștearsă
cd frontend && npm run build                                           # verificare tipuri + build
```

## Configurare

Toate setările sunt variabile de mediu; vezi [.env.example](.env.example).

| Variabilă | Implicit | Ce face |
| --- | --- | --- |
| `DATABASE_URL` | — | conexiunea PostgreSQL (obligatorie) |
| `PUBLIC_URL` | `http://localhost:8080` | adresa aplicației; din ea se fac linkurile de invitație și de Telegram |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ADMIN_NAME` | — | primul admin, creat doar când baza nu are utilizatori |
| `TELEGRAM_BOT_TOKEN` | gol | tokenul botului; gol = fără notificări |
| `APP_TIMEZONE` | `Europe/Chisinau` | fusul orar pentru „azi”, întârzieri și rezumatul dimineții |
| `DAY_CAPACITY_MINUTES` | `480` | câte minute de lucru încap într-o zi (8 ore) |
| `MORNING_SUMMARY_HOUR` | `11` | ora rezumatului de dimineață |
| `MAX_UPLOAD_MB` | `25` | mărimea maximă a unui fișier |

### Botul Telegram

1. În Telegram scrie la **@BotFather** → `/newbot` → alege un nume → primești un token.
2. Pune tokenul în `TELEGRAM_BOT_TOKEN` și repornește serverul.
3. Fiecare admin: **Setări → Conectează Telegram** → se deschide Telegram → **Start**.
4. Pentru un client: bifează „Primește notificări în Telegram” la client; clientul vede butonul pe pagina lui, sau îi trimiți linkul din fișa clientului.

## Găzduire

Imaginea Docker are ~23 MB și pornește oriunde rulează containere. Fișierele (contracte, TZ) sunt păstrate în PostgreSQL, deci serverul nu are nevoie de disc.

Botul Telegram și rezumatul de dimineață au nevoie ca serverul să ruleze continuu. Pe Google Cloud Run asta înseamnă `--min-instances=1 --no-cpu-throttling`, care nu mai intră complet în nivelul gratuit; un VPS mic merge la fel de bine. Fără Telegram, Cloud Run poate dormi între vizite.

## Structura

Harta completă a codului e în [docs/TZ.md](docs/TZ.md#81-harta-codului-unde-e-ce); fiecare fișier are la început un comentariu despre ce face.

```
backend/
  cmd/server/          pornirea serverului
  internal/api/        rutele HTTP, câte un fișier pe subiect
  internal/store/      interogările SQL și regulile de calcul (plăți, întârzieri)
  internal/db/         conexiunea și migrațiile (migrations/*.sql)
  internal/telegram/   botul, notificările, mementourile zilnice
  internal/report/     PDF-ul cu banii
  internal/format/     cum se scriu sumele și duratele
  internal/auth/       parole (bcrypt), tokenuri, limitarea încercărilor
  internal/web/        frontendul compilat, inclus în binar
frontend/src/
  pages/               ecranele (project/ și account/ au folder propriu)
  components/          componente comune
  i18n/                ro.ts, ru.ts, en.ts
  lib/                 API, tipuri, date, formatare
```

## Securitate

- Parole cu bcrypt; sesiuni în cookie `HttpOnly`, `SameSite=Lax`, `Secure` pe HTTPS; în baza de date se păstrează doar hash-ul tokenului.
- Fiecare cerere care schimbă date cere antetul `X-Requested-With` (protecție CSRF).
- Limită de încercări la login și la scrierile din conturile clienților.
- Clienții și partenerii au conturi cu parolă; invitațiile expiră în 7 zile și se păstrează doar ca hash.
- Fișierele descărcate au `Content-Security-Policy: sandbox`.
