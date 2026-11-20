---
name: QA Finding / Defect Report
about: Standar laporan hasil pengujian QA untuk mencegah pengujian berulang
title: '[QA]: <Komponen>: <Ringkasan Defect>'
labels: ['qa', 'defect']
assignees: ''
---

### 1. Metadata Pengujian
- **Komponen / Modul:** [e.g. apps/api, apps/web, @kinetiq/sdk, docker]
- **Target Git Commit / Tag / PR:** [e.g. commit hash atau PR #]
- **Lingkungan Uji:** [e.g. Local Ubuntu 24.04, Node v24, Go 1.23, Docker]
- **Tingkat Keparahan (Severity):** [Critical / High / Medium / Low]

---

### 2. Status QA Matrix
> *Ceklist area yang sudah di-cover dalam sesi QA ini agar penguji lain tidak mengulang:*
- [ ] Static Analysis & Linting (`make lint`)
- [ ] Unit & Business Logic (`make test-unit`)
- [ ] Component & Contract Integration (`make test-component`)
- [ ] Edge Case & Boundary Validation
- [ ] Security & Privacy (RBAC, UU PDP / GDPR)

---

### 3. Deskripsi Masalah (Problem Statement)
*Jelaskan secara ringkas perilaku yang tidak sesuai spesifikasi.*

---

### 4. Langkah Reproduksi (Steps to Reproduce)
1. 
2. 
3. 

---

### 5. Bukti / Log Pengujian (Expected vs Actual)
- **Expected:** 
- **Actual:** 
```text
(Lampirkan log terminal, response curl, atau error traceback)
```

---

### 6. Rekomendasi Solusi & Kriteria Regresi
- **Rekomendasi:** 
- **Automated Test to Add:** [Tulis nama test atau file test yang harus ditambahkan agar bug ini tidak regresi]
