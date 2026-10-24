## 📋 Fase 19: Database Query Performance & Read Replica Routing *(Improvement)*



Mengoptimalkan throughput kueri analitik berat pada skala data jutaan event:

- [ ] **1. Connection Pool Separation & Read-Replica Routing**:
  - Pemisahan pool write (ingestion & mutasi) dan pool read (dashboard analytics).
- [ ] **2. Adaptive Redis Query Caching**:
  - Caching bertingkat untuk kueri agregasi historis (Cohort Matrix, Funnels, Top Events) dengan TTL adaptif guna mencegah full table scan berulang.

---

