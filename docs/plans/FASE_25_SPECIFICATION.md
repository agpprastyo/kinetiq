# Spesifikasi Fase 25 — Dual-Repo Governance, Sync & Community Contribution Workflow

> **Owner (PM)**: `project-manager` · **Target**: `Core Dev` (script/CI) + `docs` (CONTRIBUTING) + `Code-Review` (gating)
> **Status**: `Backlog / Specs` ➔ `Todo` · **Priority**: `P0-Blocker` (harus siap sebelum v1.0.0 dipublikasikan di Fase 23)
> **Catatan**: Fase ini **menggantikan** Non-Goal Fase 23 *"tanpa two-way sync"* dengan mekanisme **reverse-import terkontrol** (bukan sync otomatis buta).

---

## 1. Masalah

Ada dua repo:
- **PRIVATE** `streampulse-mvp` (monorepo: self-hosted core + cloud/billing/ops).
- **PUBLIC** `agpprastyo/kinetiq` (hanya Community Edition, hasil sanitasi Fase 22).

Pertanyaan: siapa *source of truth*, bagaimana rilis mengalir, dan bagaimana kontribusi komunitas masuk **tanpa** bocor kode cloud, tanpa fork permanen yang drift.

## 2. Keputusan Arsitektur (butuh persetujuan user)

| Opsi | Source of truth | Kelebihan | Kekurangan |
| :--- | :--- | :--- | :--- |
| **A. Private-first** (export satu arah + reverse-import manual) | Private | Murah, cepat, selaras Fase 22 | Kontribusi harus di-port balik; rawan drift & konflik; commit history public = snapshot |
| **B. Public-first / Open-Core** (private memakai public sebagai dependency; modul cloud = plugin/overlay) | **Public** | Tidak ada drift; kontribusi langsung; praktik standar (GitLab/PostHog/Sentry) | Perlu refactor seam/plugin (billing, ops sebagai modul terpisah); investasi di muka |

**Rekomendasi**: **Bertahap — A untuk v1.0.0, migrasi ke B (Open-Core) sebelum v1.x ramai kontribusi.**
- Fase 25a (sebelum launch): workflow A lengkap dengan guardrail.
- Fase 25b (pasca launch): refactor ke B — `kinetiq` publik jadi *upstream*; repo private = `kinetiq` (git subtree/Go module) + `cloud/` overlay (billing, superadmin, ops). Cloud-only code **tidak pernah** menyentuh repo publik.

## 3. Workflow (Fase 25a — Private-first)

```mermaid
flowchart LR
  P[Private master] -->|release tag vX.Y.Z| X[export-self-hosted.sh + leak scan]
  X -->|PR bot: sync/vX.Y.Z| U[Public main]
  C[Kontributor PR di Public] -->|review + CI publik| M[Merge di Public]
  M -->|import-from-public.sh (cherry-pick patch)| PI[PR di Private: import/pr-N]
  PI -->|Code-Review + CI full| P
```

Aturan emas:
1. **Satu arah default**: Private → Public lewat PR bot (bukan force-push) setiap rilis. Public `main` hanya berisi hasil export + merge kontribusi.
2. **Setiap kontribusi yang di-merge di Public WAJIB diimpor ke Private** dalam ≤ 2 hari kerja (SLA), via `scripts/import-from-public.sh <commit-range>` yang membuat branch + PR di private dengan trailer `Upstream-PR: kinetiq#N` dan `Co-authored-by` kontributor.
3. Export mendeteksi **drift**: jika file di Public berubah dan belum ada di Private, export **gagal** (cegah menimpa kontribusi).
4. Cloud-only path berada di manifest `scripts/export-manifest.txt` (allow/deny list tunggal, dipakai export + leak scan).

## 4. Skenario & Antisipasi

| # | Skenario | Risiko | Antisipasi |
| :-- | :--- | :--- | :--- |
| 1 | Kontributor kirim PR bug-fix di Public | Fix tidak sampai ke Private/Cloud | SLA reverse-import, bot membuat issue/PR import otomatis saat PR merged (label `needs-import`) |
| 2 | Kontributor mengubah file yang di Private sudah berubah (konflik) | Merge hell, drift | Export gagal bila drift; import pakai 3-way merge; maintainer resolve di Private lalu export ulang |
| 3 | Kontributor menyentuh area yang di Private terhubung ke cloud (mis. ingestion quota hook) | Perubahan merusak seam cloud | Tentukan **extension points** (interface) stabil; CODEOWNERS untuk path seam; CI private menjalankan test cloud pada import |
| 4 | Kontributor mengusulkan fitur yang bentrok roadmap cloud/berbayar | Konflik arah produk | `GOVERNANCE.md` + proses RFC/Discussion; maintainer berhak menolak; label `cloud-scope` |
| 5 | **Kebocoran** kode/secret cloud ke Public (human/script error) | Fatal | Leak scan wajib di export (grep deny-list: `midtrans`, `stripe`, `superadmin`, `/ops`, `INTERNAL_`), gitleaks/GitGuardian di kedua repo, export hanya via PR bot + approval manual, dry-run default |
| 6 | Secret/riwayat lama ikut ter-export | Kebocoran history | Public = history baru; export berbasis *tree snapshot*, bukan `git filter` dari history private; rotasi semua secret sebelum launch |
| 7 | Kontributor menaruh kode berlisensi tidak kompatibel / klaim hak cipta | Risiko legal | **DCO** (`Signed-off-by`) wajib via bot; atau CLA bila rencana relicense/dual-license (putuskan sebelum launch) |
| 8 | Kontributor memasukkan backdoor/dependency berbahaya (supply chain) | Keamanan | Review wajib, Dependabot, `bun audit`/`govulncheck` di CI publik, branch protection, no auto-merge dari fork |
| 9 | CI publik pakai secret / fork PR menjalankan workflow berbahaya | Exfil secret | Fork PR: `pull_request` (bukan `pull_request_target`), tanpa secret; CI publik hanya test yang self-contained |
| 10 | Versi Public & Private tidak sinkron (tag berbeda) | Bug report tak bisa direproduksi | Satu skema versi: Public `vX.Y.Z` = Private tag `selfhost-vX.Y.Z`; export mencatat `SOURCE_SHA` di `.kinetiq-source` |
| 11 | Security vulnerability dilaporkan publik | Disclosure prematur | `SECURITY.md` + GitHub Private Vulnerability Reporting; patch di Private (embargo) → export → advisory; bila menyangkut Cloud, patch Cloud dulu |
| 12 | Hotfix kritis di Cloud (private) yang juga berlaku di self-hosted | Self-hosted tertinggal | Label `affects-selfhosted`; jalur *fast export* (patch release) dengan leak scan tetap wajib |
| 13 | Migrasi DB: Private punya migrasi cloud di antara migrasi core | Nomor/urutan bentrok, upgrade self-hosted rusak | Pisahkan direktori `migrations/core` vs `migrations/cloud`; core numbering monotonic & stabil; test upgrade `vN → vN+1` di CI |
| 14 | Breaking change SDK/API | Merusak pengguna publik | SemVer ketat, `CHANGELOG`, deprecation policy, contract test OpenAPI |
| 15 | Beban maintainer (issue/PR banjir) | Burnout, backlog | Issue/PR template, label `good first issue`, bot stale, CODEOWNERS, SLA respons publik (mis. 7 hari) |
| 16 | Kontributor eksternal ingin akses ke monorepo private | Kebocoran | Tidak pernah diberi akses; semua via Public |
| 17 | Public repo ter-fork dan fork menjual versi hosted (kompetitor) | Bisnis | Pilih lisensi sadar (Apache-2.0 vs AGPL/BSL); keputusan **sebelum** launch — tidak bisa ditarik kembali |
| 18 | Docs: konten cloud nyasar ke docs publik | Kebocoran/ kebingungan | Docs publik dibangun hanya dari manifest self-hosted; leak scan juga memindai `apps/docs` |
| 19 | Rename/refactor besar di Private merusak import patch | Import gagal | Import berbasis patch per-PR dengan path-mapping; refactor besar diumumkan & disinkronkan dengan export penuh |
| 20 | Maintainer tunggal tidak tersedia | Kontribusi macet | Dokumentasi runbook, minimal 2 maintainer dengan akses merge (bus factor) |

## 5. Deliverables

1. `scripts/export-manifest.txt` — allow/deny list tunggal (dipakai Fase 22 & 25).
2. `scripts/leak-scan.sh` — gagal bila ada token/path terlarang; dipasang di export + CI kedua repo.
3. `scripts/sync-to-public.sh` — membuat PR bot `sync/vX.Y.Z` ke Public (dry-run default), cek drift.
4. `scripts/import-from-public.sh` — cherry-pick/patch kontribusi ke branch private + path mapping + trailer.
5. Workflow GitHub: `needs-import` labeler (Public), `sync-release` (Private), DCO check, CodeQL/gitleaks.
6. Dokumen publik: `CONTRIBUTING.md`, `GOVERNANCE.md`, `SECURITY.md`, `CODEOWNERS`, PR/issue templates, `SUPPORT.md`.
7. Dokumen internal: `docs/DUAL_REPO_RUNBOOK.md` (rilis, import, hotfix, embargo security, rotasi secret).
8. **Fase 25b (RFC terpisah)**: desain Open-Core (extension points + plugin overlay cloud), migrasi source of truth ke Public.

## 6. Acceptance Criteria

- [ ] Keputusan lisensi (Apache-2.0/AGPL/BSL) & DCO vs CLA ditetapkan **sebelum** Fase 23 publish.
- [ ] Export gagal pada: drift Public, leak-scan hit, test distribusi merah (diuji dengan fixture negatif).
- [ ] Dry-run end-to-end: contoh PR kontributor di Public berhasil diimpor ke Private dengan attribution dan lulus CI full.
- [ ] Hotfix fast-export menghasilkan patch release Public dalam < 1 jam (runbook terbukti).
- [ ] `migrations/core` terpisah dari `migrations/cloud`; test upgrade antar-versi hijau.
- [ ] Semua dokumen governance publik & runbook internal tersedia dan ditinjau.
- [ ] Proteksi: branch protection, no force-push, fork-PR tanpa secret, secret scanning aktif di kedua repo.
- [ ] RFC Fase 25b (Open-Core) disetujui sebagai jalur jangka panjang.
