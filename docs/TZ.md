# TZ — Platforma de management a proiectelor BNB Innovate

*Specificație tehnică a întregii platforme, așa cum este construită. Versiunea din 18.12.2026.*

---

## 1. Scop

Platforma este software-ul intern al firmei **BNB Innovate** (logo „&lt;BNB&gt; innovate”, alb-negru). În ea se țin evidența proiectelor (site-uri, aplicații și altele), a taskurilor, a planificării pe zile, a banilor de la clienți și a înțelegerilor cu partenerii.

Clienții și partenerii au și ei acces, prin conturi proprii: își văd proiectele, pot propune taskuri și pot pune întrebări.

**Ținte:**
- Un singur loc pentru tot ce ține de un proiect: etape, taskuri, fișiere (contract, TZ), discuții și bani.
- Planificare zilnică realistă: aproximativ 8 ore de lucru efectiv pe zi și pe om, în fereastra 11:00–24:00.
- Să știi oricând cine cât are de plătit și ce e întârziat.
- Notificări pe Telegram pentru tot ce se întâmplă.
- Interfață simplă, pentru calculator, în trei limbi: română, rusă, engleză.

---

## 2. Roluri și drepturi

| Rol | Cine | Ce poate |
| --- | --- | --- |
| **Admin** | proprietarii firmei (acum 2), și dezvoltatorii | Tot: proiecte, taskuri, planificare, bani, clienți, parteneri, rapoarte, setări, utilizatori. Un admin poate fi marcat și „dezvoltator”, adică primește taskuri. |
| **Client** | clientul unui proiect, cu cont propriu | Își vede **doar proiectele lui**: etapa, progresul, taskurile, plățile și restul de plată, fișierele. Pune întrebări. Propune taskuri, dacă are acces „Poate propune”. Își editează datele de contact, parola și Telegramul. |
| **Partener** | partener cu cont propriu | Vede clienții aduși de el și proiectele lor, **fără sumele clienților** (doar progresul). Vede înțelegerile lui: ce are de primit, ce are de dat, procentul. Își editează profilul. Pe proiectele altora nu poate scrie și nu poate propune. |

**Acces client** (îl setează adminul pe fiecare client):
- **Poate propune taskuri:** vede progresul, pune întrebări și propune taskuri. Adminul le aprobă.
- **Doar vede progresul:** vede progresul și pune întrebări, dar nu propune.

**Cum se creează un cont:**
1. Adminul deschide profilul clientului sau partenerului și apasă „Creează invitația”.
2. Primește un link valabil 7 zile și îl trimite persoanei.
3. Persoana își alege parola (minimum 8 caractere).
4. De acum intră pe aceeași pagină de login, cu e-mailul ei.

Adminul poate dezactiva contul oricând; sesiunile deschise se închid imediat. Linkurile vechi fără parolă nu mai funcționează.

---

## 3. Ecranele aplicației (admin)

### 3.1 Azi (Dashboard)
- Taskurile planificate pentru azi, cu durata totală.
- Taskurile întârziate.
- Proiectele active, cu progresul, termenul și eticheta „Proiect întârziat”.
- Câte propuneri și întrebări așteaptă răspuns.
- Câți bani au de plătit clienții.

### 3.2 Planificare
- Săptămâna împărțită pe zile, cu coloana „Neplanificate”.
- Taskurile se trag cu mouse-ul pe o zi.
- Fiecare zi arată încărcarea față de capacitate (8 ore, setabil) și se înroșește peste limită.
- Se poate filtra pe persoană.

### 3.3 Proiecte
- Lista, cu filtre (Activ, Pe pauză, Finalizat, Toți) și căutare.
- Pe fiecare rând: clientul, etapa, progresul, termenul (cu eticheta „Proiect întârziat”), prețul, plata lunară și restul de plată.

### 3.4 Pagina unui proiect
**Antet:**
- Etapele, cu clic pe etapă ca să muți proiectul: **TZ → Producție → Postare → Testare → Predare → Mentenanță**.
- Progresul.
- Termenul.
- Achitat / facturat și restul de plată.

**Taburi:**
- **Taskuri**, grupate pe etape. Propunerile clienților apar separat, sus.
- **Contract și TZ:** fișiere încărcate (contract, TZ, alte atașamente).
- **Plăți:**
  - Încasările: avans sau plată, cu dată și notă.
  - Butonul „Descarcă PDF cu banii”.
  - Cardul „Lucrări în plus”, cu taskurile cu preț separat.
  - „Plăți lunare”: API, hosting, mentenanță, fiecare cu suma pe lună, ziua plății și perioada. Sub ele, lista lunilor cu **Achitat / Neachitat** și buton de bifat.
- **Parteneri:** înțelegerile cu partenerii pe acest proiect și împărțirea veniturilor.
- **Discuție cu clientul:** întrebările clientului și răspunsurile voastre.

**Câmpurile proiectului:**
- Numele.
- Clientul sau partenerul.
- Tipul (unul sau mai multe: site, aplicație, altceva).
- „Produs propriu” (proiect al firmei).
- Țara și descrierea.
- Termenul (opțional).
- Prețul (opțional), valuta și termenul de plată.
- Etapa.
- Statutul: activ, pe pauză sau finalizat.

### 3.5 Fereastra unui task
- Ce trebuie făcut și descrierea.
- Durata estimată.
- Prețul separat (opțional, pentru lucrări în plus).
- Ziua planificată și termenul.
- Responsabilul.
- Etapa.
- Statutul: de făcut, în lucru, gata, plus propus și respins pentru propunerile clienților.
- Comentarii și fișiere atașate.

### 3.6 Clienți / parteneri
- Lista, cu soldul fiecăruia: ce mai are de plătit clientul, ce are de primit sau de dat partenerul.
- Starea contului.
- Clic pe rând deschide **profilul**:
  - date de contact și notițe;
  - cardul **Cont**: invitație, acces, dezactivare;
  - proiectele și plățile;
  - pentru parteneri: clienții aduși și cardul **„Înțelegeri și sume lunare”**;
  - fișiere și istoric.

### 3.7 De răspuns
- **Propunerile clienților:** adminul le aprobă cu durată, zi, responsabil și preț separat opțional, sau le respinge.
- **Întrebările clienților:** se răspunde din discuția proiectului, apoi se marchează ca rezolvate.

### 3.8 Rapoarte
- Pe zi, săptămână sau lună (și pe persoană):
  - taskuri făcute și timp lucrat;
  - taskuri întârziate;
  - restanțe ale clienților;
  - înțelegeri deschise cu partenerii.
- Se pot printa.
- PDF cu banii pentru perioada aleasă sau pentru tot timpul.

### 3.9 Setări
- Limba.
- Conectarea la Telegram.
- Ce categorii de notificări primești și dacă primești notificări și despre propriile acțiuni.
- Utilizatorii echipei (admini și dezvoltatori).

---

## 4. Contul clientului și al partenerului

- **Acasă:**
  - Clientul își vede proiectele, cu etapa, progresul și cât mai are de plătit.
  - Partenerul vede proiectele lui, banii din înțelegeri, clienții aduși și proiectele acelor clienți.
- **Pagina proiectului** (pentru proiectele proprii ale clientului):
  - etapele și progresul;
  - plățile: facturat, achitat, rest, următoarea plată, lunile achitate sau neachitate, lucrările în plus;
  - taskurile, cu prețul celor plătite separat;
  - formularul „Propune un task”;
  - discuția cu echipa;
  - fișierele, de descărcat.
- **Profilul meu:** nume, firmă, țară, e-mail, telefon, schimbarea parolei, notificări pe Telegram.

---

## 5. Reguli de business

### 5.1 Ce are clientul de plătit
Fiecare proiect are o listă de **obligații**:
1. **Prețul fix** (dacă există), datorat la termenul de plată. Fără termen, nu devine niciodată restant.
2. Fiecare **lună a fiecărei plăți lunare**, din ziua ei de plată, de la data de început până la data de sfârșit, dacă există.
3. Fiecare **task cu preț separat**, din ziua în care s-a terminat. Cât timp nu e gata, apare „Se facturează când e gata”.

**Cum se acoperă cu banii primiți:**
- O plată marcată pe o anumită lună (butonul „Achitat”) achită exact luna aceea.
- Restul banilor acoperă obligațiile **de la cea mai veche**.

**Ce rezultă din calcul:**
- **Facturat până acum:** obligațiile ajunse la scadență.
- **Rest de plată:** cât din ele nu e acoperit.
- **Următoarea plată:** prima obligație neacoperită. Dacă data ei a trecut, proiectul e **restant**.
- Luna următoare apare în avans în listă, ca să poată fi plătită înainte.

### 5.2 Lucrări în plus după predare
- **Modificare mică** la un proiect existent: proiectul rămâne pe Mentenanță, iar taskul se adaugă acolo. Dacă se plătește separat, taskul primește **preț separat**.
- **Lucru nou, cu preț separat** (aplicație nouă, versiunea 2): se creează **proiect nou** pentru același client.

### 5.3 Parteneri
**Tipuri de parteneri:**
- **Produse comune:** produse proprii făcute împreună, cu venitul împărțit.
- **Aduce clienți:** la client se ține minte „adus de”.

**Tipuri de înțelegeri:**
- **Primim de la el** o sumă.
- **Îi dăm noi** o sumă.
- **Procentul lui** din ce a încasat proiectul (doar pe un proiect).

**Detalii:**
- O sumă se poate da **o singură dată** sau **lunar**, din luna X, cu ultima lună opțională. Exemplu: Alina plătește 100 $ pe lună.
- O înțelegere poate fi legată de un proiect sau poate fi **fără proiect**, cu valuta ei.
- La înțelegerile lunare se văd lunile Achitat / Neachitat.
- Plățile cu partenerii se înregistrează separat, iar soldul fiecărui partener apare în listă și în rapoarte.

### 5.4 Întârzieri
- **Task întârziat:** nu e gata (de făcut sau în lucru), iar ziua planificată sau termenul a trecut.
- **Proiect întârziat:** proiectul e activ, termenul a trecut și nu a ajuns încă la Predare sau Mentenanță. Proiectele pe pauză nu se consideră întârziate.

### 5.5 Planificare
- Capacitatea unei zile e de 8 ore pe persoană (setabil cu `DAY_CAPACITY_MINUTES`).
- Planificarea e manuală: adminul pune taskurile pe zile. Ce e planificat pe o zi trebuie terminat în acea zi.

---

## 6. Notificări Telegram

Botul trimite mesajele în limba fiecărui cititor. Fiecare persoană își leagă chatul printr-un link din aplicație.

**Adminii primesc orice schimbare**, pe categorii pe care fiecare le pornește sau le oprește din Setări:

| Categorie | Exemple |
| --- | --- |
| Taskuri | task nou, editat, gata, schimbat statutul sau etapa, șters, comentarii, responsabil, termen |
| Planificare | task mutat pe altă zi |
| Proiecte | proiect nou, etapă, statut, modificări, conturi de client |
| Bani | plăți, plăți lunare, luni achitate, preț separat pe task, înțelegeri și plăți cu partenerii |
| Clienți | propuneri, întrebări, răspunsuri, date de client |
| Fișiere | încărcări și ștergeri |
| Mementouri | rezumatul dimineții, taskuri întârziate, proiecte întârziate sau cu termen aproape, plăți restante |

**Mementouri zilnice**, la ora 11:00 (setabil):
- **Rezumatul dimineții:** taskurile zilei cu durata, câte taskuri sunt întârziate și câte proiecte sunt întârziate.
- **Task întârziat:** o singură dată pentru fiecare task și zi.
- **Termenul proiectului se apropie:** o dată, cu 3 zile înainte.
- **Proiect întârziat:** o dată pe săptămână, până la predare.
- **Plată restantă:** o dată pe săptămână, cât timp e restantă.

**Clienții** primesc, dacă adminul le-a permis:
- task nou în proiectul lor;
- schimbarea etapei;
- răspunsurile echipei.

Adminul își alege și dacă primește notificări despre propriile acțiuni.

---

## 7. Documente PDF

- **PDF pe proiect** (tabul Plăți):
  - **Ce s-a facturat:** prețul, lucrările în plus și fiecare lună de plată lunară, cu starea ei.
  - **Încasări:** fiecare încasare cu data, pentru ce a fost și suma.
  - Totalul, restul de plată și următoarea plată.
- **PDF pentru toată firma** (Rapoarte), pe perioada aleasă sau pe tot timpul:
  - o secțiune pe proiect, cu încasările din perioadă;
  - la final, totalurile pe valută: încasat în perioadă și rest de plată acum.
- Antetul „&lt;BNB&gt; innovate” și limba documentului urmează limba aplicației.

---

## 8. Arhitectură

```
Browser (React)  ──HTTPS──▶  Caddy (certificat automat)  ──▶  Server Go (o singură aplicație)  ──▶  PostgreSQL
                                                                     │
                                                                     └──▶ Telegram Bot API (long polling + trimitere)
```

- **Server:** Go 1.26 (biblioteca standard + `pgx`, `go-pdf/fpdf`). Un singur binar servește API-ul JSON și interfața React compilată, de pe aceeași adresă.
- **Bază de date:** PostgreSQL. Fișierele (contract, TZ, atașamente) se țin în baza de date. Schema se actualizează automat la pornire, prin migrații numerotate (`backend/internal/db/migrations`).
- **Interfață:** React 19 + TypeScript + Vite, React Query și React Router. Texte în `frontend/src/i18n` (ro, ru, en).
- **Telegram:** serverul ascultă botul (long polling) și rulează zilnic mementourile. De aceea **serverul trebuie să meargă continuu**, nu „la cerere”.

### 8.1 Harta codului (unde e ce)

Fiecare fișier are un comentariu la început despre ce face.

| Loc | Ce conține |
| --- | --- |
| `backend/cmd/server` | pornirea: configurare, bază de date, migrații, bot, server HTTP |
| `backend/internal/config` | setările din variabile de mediu |
| `backend/internal/db` | conexiunea și migrațiile SQL |
| `backend/internal/store` | toate interogările SQL și regulile de calcul: `billing.go` (ce are clientul de plătit), `partners.go` (înțelegeri), `projects.go` (progres, întârziere), `tasks.go`, `accounts.go` (conturi clienți și parteneri) |
| `backend/internal/api` | rutele HTTP (lista e în `server.go`), câte un fișier pe subiect: `projects.go`, `tasks.go`, `clients.go`, `partners.go`, `charges.go`, `messages.go`, `files.go`, `account.go` (partea clientului), `account_admin.go` (invitații), `money_pdf.go`, `overview.go` (Azi, Planificare, De răspuns, Rapoarte) |
| `backend/internal/telegram` | botul, notificările pe categorii (`activity.go`) și mementourile zilnice (`schedule.go`) |
| `backend/internal/report` | PDF-ul cu banii: conținutul (`money.go`), aranjarea (`doc.go`), textele (`texts.go`) |
| `backend/internal/format` | cum se scriu sumele și duratele (aceeași formă în Telegram și PDF) |
| `backend/internal/auth` | parole (bcrypt), tokenuri, limita de încercări la login |
| `frontend/src/pages` | ecranele, câte un fișier; `project/` (pagina proiectului) și `account/` (aplicația clientului) au folder propriu |
| `frontend/src/components` | piese folosite în mai multe locuri: fereastra taskului, lunile Achitat/Neachitat, parteneri, fișiere |
| `frontend/src/lib` | apelurile API, tipurile, formatarea, datele |
| `deploy/` | instalarea pe server: docker compose, Caddy, backup |

### 8.2 Modelul de date (tabele principale)

| Tabel | Ce ține |
| --- | --- |
| `users` | adminii și dezvoltatorii: parolă, limbă, setări de notificări |
| `clients` | clienții **și** partenerii (`kind`), tipul partenerului, „adus de”, contul (acces, parolă, invitație) |
| `projects` | proiectele: client, tipuri, termen, preț, valută, termen de plată, etapă, statut, produs propriu |
| `tasks` | taskurile: etapă, statut, durată, preț separat, zi planificată, termen, responsabil, ordinea în zi, cine l-a propus |
| `payments` | încasările de la clienți; opțional legate de o lună a unei plăți lunare |
| `monthly_charges` | plățile lunare ale unui proiect (nume, sumă, ziua plății, perioadă) |
| `project_partners` | înțelegerile cu partenerii (primim, dăm, procent; o dată sau lunar; cu sau fără proiect) |
| `partner_payments` | plățile făcute pe înțelegeri, opțional pe o lună anume |
| `messages` | comentarii la taskuri și discuția cu clientul |
| `files` | fișierele (conținutul în bază) |
| `sessions`, `client_sessions` | sesiunile de login ale adminilor și ale conturilor |
| `telegram_link_codes`, `notification_log` | codurile de conectare la Telegram (chatul se păstrează la utilizator sau client) și jurnalul „trimis o singură dată” |
| `share_links` | vechile linkuri fără parolă, dezactivate; păstrate doar pentru numele din istoric |

---

## 9. Securitate

- **Parole:** bcrypt. Invitațiile se păstrează doar ca amprentă (hash) și expiră în 7 zile.
- **Sesiuni:** cookie HttpOnly, SameSite=Lax și Secure pe HTTPS. Admin: 30 de zile. Adminii și conturile au cookie-uri separate.
- **Protecție contra cererilor false:** orice modificare cere antetul `X-Requested-With: bnb`.
- **Limite:**
  - 10 încercări de login la 15 minute, pe adresă IP;
  - limită și pentru scrierile din conturi;
  - adresa IP se ia din `X-Forwarded-For` doar cu `TRUST_PROXY=true`, adică doar în spatele Caddy.
- **Separarea datelor:** un client nu poate vedea alt proiect decât al lui, iar un partener nu vede sumele clienților.
- **Altele:** fișiere de maximum 25 MB (setabil) și antete de securitate (CSP, nosniff, frame-ancestors none).
- **Secrete:** tokenul botului Telegram și parolele stau doar în `.env` pe server. Nu intră niciodată în repository.

---

## 10. Instalare și întreținere

- **Pe calculator:** `docker compose up --build` (aplicația și PostgreSQL).
- **Pe server** (`deploy/DEPLOY.md`):
  - Docker Compose cu aplicația, PostgreSQL, Caddy (HTTPS automat pe domeniul firmei) și un container de backup.
  - **Backup:** o dată pe săptămână, se păstrează ultimele 8.
- **Setări** (`.env`):
  - `PUBLIC_URL`, `DATABASE_URL`, `ADMIN_EMAIL` / `ADMIN_PASSWORD` (primul admin);
  - `TELEGRAM_BOT_TOKEN`, `APP_TIMEZONE` (Europe/Chisinau), `MORNING_SUMMARY_HOUR` (11);
  - `DAY_CAPACITY_MINUTES` (480), `MAX_UPLOAD_MB` (25), `TRUST_PROXY`.
- **Un singur server cu botul:** un token Telegram poate fi folosit de un singur server pornit odată.
- **Actualizare:** `git pull`, apoi `docker compose up -d --build`. Migrațiile noi se aplică singure la pornire.

---

## 11. Calitate

- **Teste automate:**
  - backend: fluxul complet, securitatea, banii, partenerii, întârzierile, PDF-ul;
  - regulile de plată și de notificare au teste separate.
- **Verificare automată pe GitHub la fiecare modificare:**
  - `go vet`, `staticcheck` și testele Go, cu PostgreSQL;
  - lint pe frontend (`oxlint`) și compilarea TypeScript;
  - construirea imaginii Docker.
- **Regula de lucru:** după fiecare schimbare, codul rămâne structurat. Fiecare fișier are un singur subiect și un comentariu despre ce face, iar codul nu se duplică.
