# 00 --- Product Scope

## 1. Problem

Developer SaaS kecil membutuhkan cara sederhana untuk mengirim event
aplikasi dan melihat pemakaian produk tanpa membangun pipeline analytics
sendiri.

## 2. Target user

-   Developer yang mengintegrasikan tracking ke aplikasi web.
-   Pemilik project yang ingin melihat event volume, event populer, dan
    funnel sederhana.

## 3. Core user journeys

1.  User mendaftar atau login.
2.  User membuat project analytics.
3.  User menyalin API key project.
4.  Aplikasi mengirim event ke ingestion endpoint.
5.  Worker menyimpan event secara asynchronous.
6.  User membuka dashboard dan memfilter rentang waktu.
7.  User melihat volume event, top event names, dan funnel sederhana.

## 4. MVP features

### Authentication

-   Sign up, sign in, sign out, get current session.
-   Session cookie dikelola Better Auth.
-   Semua project dimiliki satu user; organisasi/team tidak termasuk
    MVP.

### Project management

-   List project milik user.
-   Create project.
-   View project detail dan API key.
-   Regenerate API key.
-   User tidak boleh membaca atau mengubah project milik user lain.

### Event ingestion

-   Endpoint menerima satu event atau batch kecil.
-   API key project dipakai untuk autentikasi ingestion, bukan session
    cookie.
-   Validasi ukuran body, event name, timestamp, properties, dan batch
    limit.
-   API memberi respons setelah event berhasil diterima ke queue, bukan
    setelah seluruh analytics selesai dihitung.

### Processing

-   Worker membaca antrean.
-   Retry transient failures.
-   Deduplikasi dengan event ID.
-   Worker restart tidak boleh diam-diam menghilangkan event yang masih
    pending.
-   Persistent database menjadi source of truth untuk event yang telah
    diproses.

### Analytics

-   Event volume per bucket waktu.
-   Top event names.
-   Event count berdasarkan rentang waktu.
-   Funnel sederhana 2--3 langkah berdasarkan urutan event untuk
    identifier yang sama, dengan definisi funnel yang eksplisit dan
    dibatasi rentang waktu.
-   Dashboard menggunakan project dan date range yang dipilih.

### Operational

-   Docker Compose untuk menjalankan stack.
-   Health/readiness endpoints.
-   Structured logs.
-   Automated tests di CI.
-   k6 script untuk benchmark yang bisa direproduksi.

## 5. Non-goals

Jangan implementasikan pada MVP: - Multi-tenant organizations,
invitations, billing, subscription tiers. - Data warehouse atau OLAP
database khusus. - Kafka, Kubernetes, service mesh. - SDK resmi untuk
banyak bahasa; cukup contoh JavaScript/cURL. - User-defined SQL,
arbitrary query builder, cohort builder kompleks. - Real-time WebSocket
dashboard; polling sederhana boleh. - Geo-IP, session replay, heatmaps,
A/B testing. - Guaranteed exactly-once delivery. - Data export besar
atau retention policy configurable. - Social login atau MFA kecuali
seluruh MVP sudah selesai.

## 6. Suggested limits

Buat limit sebagai konfigurasi, jangan hardcode tersebar: - Maksimum
request body ingestion: 256 KiB. - Maksimum 100 events per batch. -
Maksimum ukuran `properties` per event: 16 KiB. - `event_name`: 1--100
karakter. - Redis retry attempts: 5 sebelum dead-letter handling. -
Default dashboard date range: 24 jam terakhir. - Default query range
maksimum: 90 hari.

Nilai ini adalah default MVP dan boleh disesuaikan setelah benchmark,
tetapi harus tetap terdokumentasi dan dites.

## 7. MVP acceptance criteria

-   User bisa signup/signin/signout.
-   User A tidak dapat mengakses project User B meski mengetahui ID
    project.
-   Ingestion menolak API key invalid, payload invalid, batch terlalu
    besar, dan body terlalu besar.
-   Respons ingestion hanya sukses jika queue menerima event.
-   Event yang dikirim muncul di dashboard setelah worker memprosesnya.
-   Pengiriman event ID yang sama tidak menambah event tersimpan dua
    kali.
-   Worker dapat restart dan melanjutkan pesan pending.
-   Analytics memfilter project dan waktu dengan benar.
-   `docker compose up --build` menjalankan layanan yang diperlukan.
-   README menjelaskan setup, migration, test, demo ingestion, dan load
    test.
