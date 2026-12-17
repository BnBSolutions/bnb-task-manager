# Instalare pe server

Ghid pentru a pune BNB Task Manager pe un server propriu, cu domeniu, HTTPS și backup săptămânal automat.

Totul rulează în Docker, cu 4 containere:

| Container | Ce face |
| --- | --- |
| `app` | aplicația (Go + interfața React), un singur proces |
| `db` | PostgreSQL 17; datele stau în volumul Docker `bnb_db` |
| `caddy` | primește traficul pe 80/443, ia singur certificatul HTTPS (Let's Encrypt) și îl reînnoiește |
| `backup` | o dată la 7 zile face o copie a bazei în `deploy/backups/` și păstrează ultimele 8 |

## 1. De ce ai nevoie

- Un server Linux (VPS) cu Ubuntu 24.04 sau Debian 12. Ajung 1 vCPU, 1–2 GB RAM și 20 GB disc.
- Un domeniu sau subdomeniu, de exemplu `tasks.firma.md`.
- Acces la repository-ul privat `BnBSolutions/bnb-task-manager`, printr-un cont GitHub cu acces sau printr-un deploy key.
- Tokenul botului Telegram, dacă vreți notificări. Îl are Ion.

Aplicația trebuie să ruleze non-stop, pentru că botul Telegram și rezumatul de dimineață rulează în ea. De aceea nu se potrivește cu găzduirile „serverless” care o opresc când nu e folosită.

## 2. DNS

La firma unde e domeniul, adaugă o înregistrare **A**: `tasks.firma.md` → IP-ul serverului. Dacă serverul are IPv6, adaugă și o **AAAA**.

Verifică cu `ping tasks.firma.md` că răspunde IP-ul serverului înainte de pasul 5. Altfel Caddy nu poate lua certificatul.

## 3. Pregătirea serverului

```bash
# Docker + Docker Compose
curl -fsSL https://get.docker.com | sh

# firewall: doar SSH, HTTP și HTTPS
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443
sudo ufw enable
```

## 4. Codul și configurarea

```bash
sudo mkdir -p /opt/bnb && sudo chown $USER /opt/bnb
git clone git@github.com:BnBSolutions/bnb-task-manager.git /opt/bnb/app
cd /opt/bnb/app/deploy
cp .env.example .env
chmod 600 .env
nano .env
```

Ce completezi în `deploy/.env`:

| Variabilă | Ce pui |
| --- | --- |
| `DOMAIN` | domeniul de la pasul 2, fără `https://`, de exemplu `tasks.firma.md` |
| `POSTGRES_PASSWORD` | o parolă lungă, generată cu `openssl rand -hex 24`. Nu o schimba după prima pornire, pentru că baza a fost creată cu ea. |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ADMIN_NAME` | primul admin. Se folosește doar când baza e goală. Schimbă parola din aplicație după prima intrare. |
| `TELEGRAM_BOT_TOKEN` | tokenul de la @BotFather. Gol înseamnă fără notificări. |
| `BACKUP_EVERY_DAYS` / `BACKUP_KEEP` | implicit o copie la 7 zile, ultimele 8 păstrate (aproximativ 2 luni) |
| `APP_TIMEZONE`, `MORNING_SUMMARY_HOUR`, ... | opționale; valorile implicite sunt cele de la Ion |

`.env` conține parole și tokenul botului. Nu îl pune niciodată în git, pentru că e deja în `.gitignore`.

## 5. Pornire

```bash
cd /opt/bnb/app/deploy
docker compose -f docker-compose.prod.yml --env-file .env up -d --build
```

Verificare:

```bash
docker compose -f docker-compose.prod.yml ps            # toate 4 „running”
docker compose -f docker-compose.prod.yml logs app      # "listening" și "telegram":true
curl https://tasks.firma.md/healthz                     # {"status":"ok"}
```

Deschide `https://tasks.firma.md` și intră cu `ADMIN_EMAIL` și `ADMIN_PASSWORD`.

> Ca să nu scrii de fiecare dată `-f docker-compose.prod.yml --env-file .env`:
> `echo "alias bnb='docker compose -f /opt/bnb/app/deploy/docker-compose.prod.yml --env-file /opt/bnb/app/deploy/.env'" >> ~/.bashrc`
> apoi `bnb ps`, `bnb logs -f app` și așa mai departe.

## 6. Actualizări

Când apare o versiune nouă pe `main`:

```bash
cd /opt/bnb/app
git pull
cd deploy
docker compose -f docker-compose.prod.yml --env-file .env up -d --build
```

Migrațiile bazei de date rulează singure la pornire. Datele nu se pierd, pentru că stau în volumul `bnb_db`.

Înainte de o actualizare mare, fă un backup manual (vezi mai jos).

## 7. Backup

**Automat:** containerul `backup` verifică în fiecare oră. Dacă ultima copie are mai mult de 7 zile, sau nu există nicio copie, face una nouă. Prima copie se face imediat după prima pornire. Repornirile nu strică ritmul, iar copiile mai vechi decât ultimele 8 se șterg.

Copiile sunt în `/opt/bnb/app/deploy/backups/`, cu nume de forma `bnb-2027-01-10_0300.dump`. Conțin tot ce e în aplicație: proiecte, taskuri, plăți, parteneri, mesaje și fișierele încărcate (contracte, TZ).

**Backup manual, oricând:**

```bash
docker compose -f docker-compose.prod.yml --env-file .env exec backup sh /backup.sh now
```

**Verifică** din când în când că apar fișiere noi:

```bash
ls -lh /opt/bnb/app/deploy/backups/
docker compose -f docker-compose.prod.yml logs backup
```

**Recomandat:** copiază backup-urile și în afara serverului, ca să nu le pierzi dacă se strică serverul. Exemple: `rclone` către Google Drive sau Backblaze, sau un `rsync` săptămânal pe alt calculator:

```bash
# pe alt calculator, de exemplu din cron, o dată pe săptămână
rsync -avz user@server:/opt/bnb/app/deploy/backups/ ~/bnb-backups/
```

## 8. Restaurare din backup

Restaurarea **înlocuiește** toate datele din aplicație cu cele din copie.

```bash
cd /opt/bnb/app/deploy
F=backups/bnb-2027-01-10_0300.dump      # copia aleasă

# 1. oprește aplicația, ca să nu scrie nimeni în timpul restaurării
docker compose -f docker-compose.prod.yml --env-file .env stop app

# 2. golește baza și încarcă copia
docker compose -f docker-compose.prod.yml --env-file .env exec -T db \
  psql -U bnb -d bnb -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
docker compose -f docker-compose.prod.yml --env-file .env exec -T db \
  pg_restore -U bnb -d bnb --no-owner < "$F"

# 3. pornește aplicația
docker compose -f docker-compose.prod.yml --env-file .env start app
```

Dacă vrei să verifici o copie fără să atingi datele reale, încarc-o într-o bază separată:

```bash
docker compose -f docker-compose.prod.yml --env-file .env exec -T db createdb -U bnb bnb_check
docker compose -f docker-compose.prod.yml --env-file .env exec -T db pg_restore -U bnb -d bnb_check --no-owner < "$F"
docker compose -f docker-compose.prod.yml --env-file .env exec -T db psql -U bnb -d bnb_check -c "select count(*) from projects"
docker compose -f docker-compose.prod.yml --env-file .env exec -T db dropdb -U bnb bnb_check
```

**Mutare pe alt server:** instalezi ca la pașii 1–5, cu același `.env`, apoi restaurezi ultima copie și muți DNS-ul.

## 9. Telegram

După pornire, fiecare admin intră în aplicație la **Setări → Notificări Telegram**, apasă **Conectează Telegram** și apoi **Start** în bot.

Botul folosește „long polling”: serverul întreabă Telegram, deci nu e nevoie de webhook sau de porturi în plus.

Un token de bot poate fi folosit **de o singură instalare în același timp**. Dacă aplicația merge și pe un calculator local cu același token, oprește-o acolo sau scoate-i tokenul din `.env`, altfel cele două își fură mesajele.

## 10. Probleme frecvente

| Simptom | Cauză / soluție |
| --- | --- |
| Site-ul nu se deschide, iar `logs caddy` arată erori ACME | DNS-ul nu arată încă spre server sau portul 80/443 e blocat. Verifică pasul 2 și firewall-ul. |
| Nu poți intra, deși parola e corectă | Ai deschis site-ul pe `http://` în loc de `https://`, sau `DOMAIN` diferă de adresa din browser. |
| `logs app`: `telegram ... Unauthorized` | Token greșit sau revocat. Pune-l pe cel nou în `.env` și rulează `up -d`. |
| `logs app`: `conflict: terminated by other getUpdates` | Același token rulează și în altă parte (vezi pasul 9). |
| Prea multe încercări de login | Limita e de 10 încercări la 15 minute pe IP. Așteaptă. |
| Discul se umple | `docker system prune` (șterge imaginile vechi) și verifică mărimea folderului `backups/`. |
