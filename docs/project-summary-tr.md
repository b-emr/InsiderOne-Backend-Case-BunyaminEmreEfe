# Insider One Backend ve DevOps Case — Proje Özeti

Bu doküman, Insider One tarafından verilen Backend ve DevOps Caseleri baz alınarak tamamlanan projenin dökümantasyonudur.

- **GitHub:** https://github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe  
- **Public demo:** http://51.20.68.60  

---

## 1. Kısa proje tanımı

**Insider One Backend Case**, Go ile geliştirilmiş bir **4 takımlı futbol ligi simülasyonu** backend’idir. Veriler **PostgreSQL 16** üzerinde kalıcıdır; fikstür, maç sonuçları, puan durumu ve (hafta 4 sonrası) Monte Carlo şampiyonluk tahminleri hesaplanır.

Proje yalnızca API değildir:

- **Static UI:** `web/static/` altında vanilla HTML/CSS/JS; ayrı frontend build yok, `http://localhost:8080` veya public URL üzerinden sunulur.
- **Kimlik doğrulama:** JWT tabanlı login (kayıt yok, seed kullanıcılar).
- **Ask LLM:** Google Gemini ile doğal dilde lig sorusu (opsiyonel, `LLM_ENABLED`).
- **Operasyon:** health/ping/metrics, Docker, Helm, GitHub Actions CI, EC2 + minikube deploy.

---

## 2. Backend mimarisi özeti

### Katmanlar

| Katman | Konum | Sorumluluk |
|--------|--------|------------|
| Giriş noktası | `cmd/api/` | Config yükleme, DB, repository/service/handler wiring, HTTP sunucu |
| Domain | `internal/domain/` | Takım, maç, puan, fikstür üretimi/doğrulama, lig kuralları sabitleri |
| Repository | `internal/repository/`, `internal/repository/postgres/` | Arayüzler + PostgreSQL implementasyonu |
| Service | `internal/service/` | Lig oynatma, maç düzenleme, tahmin, auth, takım, LLM orchestration |
| Simulation | `internal/simulation/` | `StrengthSimulator` — takım gücüne göre skor üretimi |
| HTTP | `internal/http/`, `internal/http/v1/`, `internal/http/handler/` | Router, middleware, ince handler’lar |
| Config | `internal/config/` | Ortam değişkenleri, varsayılanlar, üretimde zorunlu alanlar |
| LLM | `internal/llm/`, `internal/llm/gemini/`, `internal/llmprovider/`, `internal/llmwiring/` | Prompt/context, Gemini client, factory, servis bağlama |

### Tasarım ilkeleri

- **Handler’lar ince:** JSON decode/encode ve HTTP status; iş kuralları `service` ve `domain` içinde.
- **Arayüz tabanlı repository:** PostgreSQL somut implementasyon; testlerde mock/stub kullanılabilir.
- **Constructor DI:** `cmd/api/main.go` içinde repository → service → handler zinciri; global state yok.
- **Struct composition:** Örneğin takım gücü `domain.Team` + `Strength` birleşimi.

Detaylı katman diyagramı: [architecture.md](architecture.md).

---

## 3. Lig simülasyonu özellikleri

### Lig yapısı (koddan doğrulanmış)

| Kural | Değer | Kaynak |
|-------|--------|--------|
| Takım sayısı | 4 | `domain.TeamCount` |
| Hafta sayısı | 6 | `domain.TotalWeeks` |
| Haftalık maç | 2 | `domain.MatchesPerWeek` |
| Toplam maç | 12 | `domain.TotalMatches` |
| Başlangıç haftası | 0 (henüz oynanmamış) | `domain.InitialWeek`, migration `000004` |
| Çift devre | Her çift sezonda **2 kez** karşılaşır | `domain.GenerateSchedule` |
| Ardışık rövanş | Aynı çift **arka arkaya haftalarda** oynamaz | `fillScheduleWeeks` kısıtı |

Fikstür, reset sırasında geçerli schedule yoksa Go’da `domain.GenerateSchedule` ile üretilir (`SIMULATION_SEED`). SQL seed migration (`000002`) yalnızca reset sonrası doldurmayı hatırlatır.

### Hafta ilerlemesi

- **`current_week`:** Son tamamlanan hafta (0–6). Hafta 0’da maç oynanmamış kabul edilir.
- **Next Week (`POST /api/v1/league/play-next-week`):** Sıradaki haftanın 2 maçını simüle eder, sonuçları yazar, puan durumunu günceller.
- **Play All (`POST /api/v1/league/play-all`):** Kalan tüm haftaları sırayla oynatır; sezon tamamlanınca durur.
- **Reset League (`POST /api/v1/league/reset`):** Tüm sonuçları temizler, `current_week = 0`, sıfır puan; geçerli 6 haftalık fikstür korunur veya yeniden üretilir.

### Diğer özellikler

- **Puan durumu:** Galibiyet/beraberlik/mağlubiyet, averaj, sıralama kuralları `domain` içinde.
- **Maç listeleme:** Tüm maçlar, hafta listesi, haftaya göre maçlar (`GET` endpoints).
- **Manuel skor:** `PUT /api/v1/matches/{id}` — public (JWT gerekmez); standings yeniden hesaplanır.
- **Şampiyonluk tahminleri:** `current_week >= 4` iken Monte Carlo (`domain.PredictionsAvailableAfterWeek = 4`); öncesi API hata döner, UI uygun mesaj gösterir.

---

## 4. UI özellikleri

Statik sayfa: `web/static/index.html`, `app.js`, `styles.css`. Sunucu `internal/http/static.go` ile `/` ve `/static/*` servis eder.

| Panel / özellik | Davranış |
|-----------------|----------|
| **Lig tablosu** | `GET /api/v1/league/state` — PTS, P, W, D, L, GD; tıklanabilir takım satırları (aşağıya bakın) |
| **Haftalık maç sonuçları** | Son oynanan haftanın 2 maçı; hafta 0’da boş mesaj |
| **Şampiyonluk tahminleri** | Hafta 4+ olasılıklar veya sezon bitince şampiyon |
| **Takım detayı (modal)** | Lig tablosundan açılır; `GET /api/v1/teams/{id}` |
| **Attack/defense düzenleme** | Aynı modal içinde **Save** → `PUT /api/v1/teams/{id}` (yalnızca `attack_power`, `defense_power`, 1–100) |
| **Login paneli** | Email/şifre; token `localStorage`; sayfa yükünde `GET /api/v1/auth/me` |
| **Ask LLM** | Giriş + `LLM_ENABLED=true` gerekir; `POST /api/v1/llm/ask` |

### Takım detayı — lig tablosundan tıklama

Lig tablosundaki her takım satırı (`team_id` standings’te mevcutsa) tıklanabilir; satır `league-row-clickable` stili ve klavye erişimi (`role="button"`, Enter) ile işaretlenir. Tıklanınca **takım detay modalı** (`#team-modal`) açılır:

1. UI `GET /api/v1/teams/{id}` çağırır (JWT gerekmez; okuma public).
2. Yüklenirken modal içinde loading gösterilir; hata olursa mesaj modalda kalır.
3. Başarılı yanıtta modalda görünenler: takım adı ve güç değerleri (`attack_power`, `defense_power`), güncel sıra/istatistik, o takımın tüm fikstürü (oynanmış ve planlanmış maçlar, hafta ve skorlarla).
4. Giriş yapılmış ve yetki varsa (`super_admin` her takım, `team_admin` yalnızca kendi takımı) aynı modalda 1–100 arası güç alanları ve **Save** butonu görünür; kayıt `PUT /api/v1/teams/{id}` ile yapılır, ardından detay ve lig state yenilenir.
5. Modal **Kapat** veya dışarı tıklama ile kapanır.

Böylece lig tablosu hem özet görünüm hem de takım bazlı derinlemesine inceleme/düzenleme giriş noktasıdır; ayrı bir “takımlar listesi” sayfası yoktur.

**Yetkisiz işlemler:** Backend **401** (token yok/geçersiz) ve **403** (ör. `team_admin` başka takımı güncellemeye çalışırsa) döner. UI bu hataları panel/alert ile gösterir; league action butonları yalnızca giriş sonrası ve `super_admin` için anlamlı çalışır.

---

## 5. Authentication / Authorization

### Genel

- **JWT (HMAC HS256):** `POST /api/v1/auth/login` → `access_token`; korumalı route’larda `Authorization: Bearer`.
- **Kayıt (register) yok:** Kullanıcılar migration ile seed edilir.
- **Şifre saklama:** Veritabanında yalnızca **bcrypt hash** (`users.password_hash`); düz metin şifre tutulmaz.

### Roller

| Rol | Yetki |
|-----|--------|
| `super_admin` | Tüm takımların gücünü güncelleme; **Reset / Next Week / Play All** |
| `team_admin` | Yalnızca kendi `team_id` takımının `attack_power` / `defense_power` güncellemesi |

### Demo kullanıcılar

**Ortak demo şifre (yalnızca local/test):** `user1234`  
*(README ve `migrations/000006_users.up.sql` ile uyumlu; production’da değiştirilmelidir.)*

| E-posta | Rol | Takım |
|---------|-----|--------|
| `superadmin@league.local` | `super_admin` | — |
| `arsenal.admin@league.local` | `team_admin` | Arsenal |
| `chelsea.admin@league.local` | `team_admin` | Chelsea |
| `liverpool.admin@league.local` | `team_admin` | Liverpool |
| `mancity.admin@league.local` | `team_admin` | Manchester City |

`team_id`, seed’deki takım adlarından (`000001_init.up.sql`) çözülür.

### Endpoint yetki özeti

- **Public:** Lig/maç/tahmin/takım **GET**, `PUT /matches/{id}`, `POST /auth/login`.
- **Bearer gerekli:** `GET /auth/me`, `PUT /teams/{id}`, `POST /llm/ask`.
- **Bearer + `super_admin`:** `POST /league/reset`, `/play-next-week`, `/play-all`.

---

## 6. LLM / Gemini entegrasyonu

### Ask LLM

- Endpoint: `POST /api/v1/llm/ask`, body: `{"message":"..."}`.
- **Yalnızca authenticated** kullanıcı (`super_admin` veya `team_admin`).
- Provider: **Google Gemini** (`LLM_PROVIDER=gemini`), model varsayılan `gemini-2.5-flash`.
- **`LLM_API_KEY`:** Yalnızca backend ortamı / Kubernetes Secret; frontend ve API yanıtında **asla** dönmez.

### Her istekte LLM context’i (`LeagueContext`)

Sunucu tarafında `LeagueContextBuilder` ile oluşturulur; kullanıcıya ham prompt gönderilmez.

| Alan | İçerik |
|------|--------|
| `current_week`, `is_finished` | Lig durumu |
| `standings` | Güncel puan durumu |
| `teams` | `attack_power`, `defense_power` |
| `current_week_matches` | İlgili hafta maçları |
| `played_matches` | Oynanmış maçlar |
| `remaining_fixtures` | Kalan fikstür |
| `predictions` | **Yalnızca hafta ≥ 4** ve servis başarılıysa resmi Monte Carlo % |
| Kullanıcı sorusu | `PromptBuilder` ile system instruction + JSON context + `message` |

**Hafta 4 öncesi:** Resmi `predictions` context’e girmez; system prompt, modele **etiketli analitik tahmin** (LLM estimate) yapmasına izin verir — backend `GET /predictions` kuralı değişmez.

### Ortam değişkenleri

| Değişken | Varsayılan | Açıklama |
|----------|------------|----------|
| `LLM_ENABLED` | `false` | Master switch; kapalıyken **503** |
| `LLM_PROVIDER` | `gemini` | Provider id |
| `LLM_MODEL` | `gemini-2.5-flash` | Gemini model |
| `LLM_API_KEY` | (boş) | Google AI Studio anahtarı; `LLM_ENABLED=true` iken startup’ta zorunlu |
| `LLM_TIMEOUT_SECONDS` | `20` | HTTP timeout |
| `LLM_MAX_PROMPT_CHARS` | `1000` | Mesaj üst sınırı |

Detay: [llm-roadmap.md](llm-roadmap.md).

---

## 7. Environment ve local çalışma

### `.env` / `.env.example`

- Şablon: `.env.example` → kopyala: `cp .env.example .env` (gitignore’da).
- **Go API `.env` dosyasını okumaz;** yalnızca process environment kullanır (`internal/config`).
- **Docker Compose:** `api` servisi `env_file: .env` + `environment`; `DATABASE_URL` compose içinde `postgres:5432` ile override edilir.

### Veritabanı URL farkı

| Ortam | `DATABASE_URL` |
|--------|----------------|
| Host (`make migrate-up`, native `make run`, `psql`) | `postgres://league:league@localhost:5433/league?sslmode=disable` |
| Compose `api` konteyneri | `postgres://league:league@postgres:5432/league?sslmode=disable` |

Postgres host portu **5433** (`5433:5432` publish).

### Eksik env davranışı (`internal/config`)

- `APP_ENV=local` (varsayılan): `DATABASE_URL` / `JWT_SECRET` boşsa **uyarı + local default** (geliştirme).
- `APP_ENV=production`: `DATABASE_URL` ve güçlü `JWT_SECRET` **zorunlu**; aksi halde startup hata.
- `LLM_ENABLED=true` ve boş `LLM_API_KEY` → startup hata.

### Makefile hedefleri (gerçek isimler)

| Hedef | Açıklama |
|-------|----------|
| `make compose-up` | `docker compose up --build -d --wait` + `migrate-up` |
| `make compose-down` | Stack’i durdur |
| `make compose-logs` / `compose-ps` | Log / durum |
| `make compose-smoke` | `/ping`, `/healthz`, `/version`, `/metrics`, `/api/v1/league/state` curl |
| `make docker-up` / `docker-down` | Yalnızca Postgres |
| `make migrate-up` | Host DSN ile tüm `.up.sql` migration’ları (`COMPOSE_DATABASE_URL` varsayılan) |
| `make run` | `build` + native binary |
| `make test` | `go test ./...` |
| `make ci-local` | `go mod download` + `go test ./...` |
| `make docker-build` / `docker-run` | Image build / tek konteyner çalıştırma |
| `make docker-test-smoke` | `compose-smoke` alias |
| `make helm-install-dev` / `helm-upgrade-dev` | minikube/EC2 Helm |

Önerilen local akış:

```bash
make compose-up
make compose-smoke
# UI: http://localhost:8080
```

---

## 8. Database ve migration

- **PostgreSQL 16** (`postgres:16-alpine` in Compose).
- Migration’lar uygulama tarafından otomatik çalışmaz; **`make migrate-up`** (host `psql`) veya deploy öncesi manuel uygulama gerekir.

| Dosya | Özet |
|-------|------|
| `000001_init.up.sql` | `teams`, `matches`, `league_state`; 4 takım seed |
| `000002_seed_fixtures.up.sql` | Fikstürün Go reset ile doldurulacağı notu |
| `000003_six_week_league.up.sql` | 6 hafta / 12 maç constraint güncellemesi |
| `000004_week_zero.up.sql` | `current_week` 0–6, başlangıç haftası 0 |
| `000005_team_power.up.sql` | `attack_power` / `defense_power` (1–100) |
| `000006_users.up.sql` | `users` tablosu + bcrypt hash’li demo kullanıcılar |

### Tablolar (kısa)

- **`teams`:** id, name, attack_power, defense_power  
- **`matches`:** hafta, ev/deplasman, skor, status (`scheduled` / `played`)  
- **`league_state`:** tek satır (id=1), current_week, completed_weeks, is_complete  
- **`users`:** email, password_hash, role, team_id  

Örnek sorgular: [sql.md](sql.md).

---

## 9. Docker / Kubernetes / Deploy

### Dockerfile

**Multi-stage:** `golang:1.26.3-alpine` builder → `alpine:3.21` runtime; static binary, `web/static` ve `migrations` kopyalanır; non-root `app` kullanıcı; `HEALTHCHECK` → `/healthz`.

### Docker Compose (local)

- Servisler: `postgres` (5433), `api` (8080).
- `make compose-up` health + migration zinciri.

### Helm (`charts/league-api`)

| Bileşen | İçerik |
|---------|--------|
| `values.yaml` | Varsayılanlar, ConfigMap alanları, Secret placeholder, probes, resources |
| `values-dev.yaml` | minikube/Track A: ingress `league-api.dev.local`, debug log |
| `values-prod.yaml` | 2 replica, production `appEnv`, TLS ingress örneği |
| **ConfigMap** | `APP_ENV`, `HTTP_ADDR`, `SIMULATION_SEED`, JWT süresi, `LLM_*` (secret olmayan) |
| **Secret** | `databaseUrl`, `jwtSecret`, `llmApiKey` |
| **Probes** | Liveness/readiness → `GET /healthz` |
| **Resources** | Örn. request 50m CPU / 64Mi, limit 200m / 128Mi |

### EC2 + minikube (Track A)

1. `scripts/ec2-bootstrap.sh` — Docker, minikube, ingress hazırlığı.  
2. Host **Nginx** reverse proxy → minikube ingress (`Host: league-api.dev.local`).  
3. Public erişim: **http://51.20.68.60** (Nginx → cluster).

### Manuel deploy (README ile uyumlu)

CI image push sonrası EC2’de:

```bash
ssh -i your-key.pem ubuntu@<EC2_PUBLIC_IP>
cd ~/InsiderOne-Backend-Case-BunyaminEmreEfe
git pull
helm upgrade --install league-api ./charts/league-api \
  -f ./charts/league-api/values-dev.yaml \
  --set image.repository=ghcr.io/b-emr/insider-league-api \
  --set image.tag=latest \
  --set image.pullPolicy=Always \
  --set secret.databaseUrl='postgres://league:league@league-postgres:5432/league?sslmode=disable' \
  --set secret.jwtSecret='<JWT_SECRET>'
kubectl rollout restart deployment/league-api
kubectl rollout status deployment/league-api
```

Ask LLM için ek: `--set config.llmEnabled=true --set secret.llmApiKey='<gemini-key>'` (gerçek anahtarı commit etmeyin).

**Otomatik deploy:** GitHub Actions **yalnızca CI + GHCR push** yapar; EC2/minikube’ye **otomatik deploy workflow’u yok** (bilinçli olarak manuel).

---

## 10. CI/CD

Workflow: `.github/workflows/ci.yml` (tek workflow; ayrı CD workflow **yok**).

| Job | Adımlar |
|-----|---------|
| **test** | Checkout, Go (`go.mod` sürümü), `go test ./...` |
| **docker** (test sonrası) | Buildx build, **Trivy** image scan (HIGH/CRITICAL, `--ignore-unfixed`), koşullu **GHCR push** |

### GHCR image adı

```text
ghcr.io/<owner>/insider-league-api:<git-sha>
ghcr.io/<owner>/insider-league-api:latest    # main branch
ghcr.io/<owner>/insider-league-api:<tag>    # v* tag
```

`IMAGE_NAME` workflow env: `insider-league-api`. Örnek owner: `b-emr`.

### Push kuralları

- **PR:** test + build + Trivy; **push yok**
- **main** veya **`v*` tag:** image GHCR’ye push

### Manuel deployment akışı

1. CI yeşil + image GHCR’de  
2. SSH ile EC2  
3. `helm upgrade` + `kubectl rollout`  
4. `curl http://<EC2_PUBLIC_IP>/ping` veya host Nginx üzerinden smoke  

---

## 11. API endpoint özeti

### Operations (prefix yok)

| Method | Path |
|--------|------|
| GET | `/ping`, `/healthz`, `/version`, `/metrics`, `/health` |

### `/api/v1`

| Grup | Method | Path | Auth |
|------|--------|------|------|
| **auth** | POST | `/auth/login` | — |
| | GET | `/auth/me` | Bearer |
| **league** | GET | `/league/state`, `/league/table` | — |
| | POST | `/league/reset`, `/play-next-week`, `/play-all` | Bearer + super_admin |
| **matches** | GET | `/matches`, `/weeks`, `/weeks/{week}/matches` | — |
| | PUT | `/matches/{id}` | — |
| **predictions** | GET | `/predictions` | — (hafta 4+ veri) |
| **teams** | GET | `/teams/{id}` | — |
| | PUT | `/teams/{id}` | Bearer (rol kısıtı) |
| **llm** | POST | `/llm/ask` | Bearer |

Tam koleksiyon: [postman_collection.json](postman_collection.json).

### Static

| Path | Açıklama |
|------|----------|
| `/` | `index.html` |
| `/static/*` | CSS/JS |

---

## 12. Test ve doğrulama

| Kontrol | Komut / aksiyon |
|---------|------------------|
| Unit testler | `go test ./...` veya `make test` |
| Liveness | `curl -s http://localhost:8080/ping` → `pong` |
| Readiness | `curl -s http://localhost:8080/healthz` → `"status":"ok"` |
| Compose smoke | `make compose-smoke` |
| UI (local) | http://localhost:8080 |
| UI (public) | http://51.20.68.60 |
| Login | `POST /api/v1/auth/login` (demo kullanıcı + `user1234`) |
| LLM | Login + `.env`’de `LLM_ENABLED=true` + geçerli `LLM_API_KEY` → `POST /api/v1/llm/ask` |
| K8s deploy | `kubectl rollout status deployment/league-api` |
| Helm şablon | `make helm-lint`, `make helm-template-dev` |

---

## 13. Kapanış

Proje, başlangıçtaki **Go lig simülasyonu backend case** gereksinimlerinin ötesine geçerek uçtan uca bir referans uygulamasına dönüştü. Şirket içerisinde kullanılan frameworklere daha çok hakim olabilmek adına Deploy aşamasında Insider One tarafından verilen DevOPS Case'ine bağlı kalındı:

- Katmanlı backend + table-driven testler  
- Static UI (lig, takım, login, Ask LLM)  
- JWT auth ve rol tabanlı yetkilendirme  
- Gemini tabanlı LLM (backend-only secret)  
- PostgreSQL migration’ları  
- Docker Compose local stack  
- Helm + EC2 minikube + Nginx public URL  
- GitHub Actions (test, Trivy, GHCR) ve **manuel** production deploy  

İlgili dokümanlar: [README.md](../README.md), [architecture.md](architecture.md), [auth-roadmap.md](auth-roadmap.md), [ui-roadmap.md](ui-roadmap.md), [llm-roadmap.md](llm-roadmap.md), [prompt-log.md](prompt-log.md).
