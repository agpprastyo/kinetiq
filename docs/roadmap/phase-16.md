## 📋 Fase 16: Ingestion Intelligence — Client Fingerprinting & Geo-IP/Device Breakdown *(Fitur Baru)*



Pengayaan metadata event otomatis tanpa membebani developer klien:

- [ ] **1. Server-Side Client Enrichment**:
  - Deteksi otomatis Geo-IP (Negara, Kota) dari IP remote klien tanpa menyimpan IP sensitif secara permanen.
  - Parser User-Agent otomatis untuk mengekstrak Browser (Chrome/Safari/Firefox), Sistem Operasi (macOS/Windows/Linux/iOS/Android), dan Form-Factor Device (Desktop/Mobile/Tablet).
  - Injeksi otomatis metadata enrichment ke kolom `properties` (`$geo_country`, `$device_type`, `$os`, `$browser`).
- [ ] **2. Demographic & Device Analytics Widgets**:
  - Komponen visual donat & bar chart distribusi Device dan Peta Negara di overview dashboard proyek.

---

