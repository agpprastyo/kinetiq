## 📋 Fase 25: Dual-Repo Governance, Sync & Community Contribution *(Public Release — wajib sebelum Fase 23 publish)*



Mengatur pemeliharaan dua repo (private monorepo + public `kinetiq`), sinkronisasi, dan kontribusi komunitas tanpa kebocoran kode cloud:

- [ ] **1. Keputusan Fondasi**: lisensi (Apache-2.0/AGPL/BSL), DCO vs CLA, source of truth (A: private-first → B: open-core).
- [ ] **2. Sync Tooling**: `export-manifest.txt`, `leak-scan.sh`, `sync-to-public.sh` (PR bot, deteksi drift), `import-from-public.sh` (reverse-import + attribution).
- [ ] **3. Governance & Security**: CONTRIBUTING/GOVERNANCE/SECURITY/CODEOWNERS, fork-PR tanpa secret, embargo vulnerability, runbook hotfix.
- [ ] **4. Migrasi DB**: pisah `migrations/core` & `migrations/cloud` + test upgrade antar versi.
- [ ] **5. Fase 25b (RFC)**: Open-Core — public jadi upstream, modul cloud sebagai overlay private.

---

