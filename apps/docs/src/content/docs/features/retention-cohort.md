---
title: Retention & Cohort Matrix
description: Analisis retensi kohort pengguna mingguan/bulanan dan pola churn.
---

Fitur **Cohort Retention** (Fase 8) memungkinkan Anda mengukur *stickiness* produk dengan mengelompokkan pengguna berdasarkan waktu pertama kali mereka aktif, lalu mengamati berapa banyak yang kembali pada minggu-minggu berikutnya.

## Tampilan Heatmap Kohort

Tilik merender matriks retensi interaktif:
- **Baris (Cohort Group)**: Tanggal atau minggu awal pengguna bergabung.
- **Kolom (Interval Periode)**: Persentase pengguna yang kembali aktif pada W+0, W+1, W+2, W+3, W+4.
- **Gradasi Warna**: Warna hijau/biru pekat menunjukkan retensi tinggi, sementara warna memudar menunjukkan churn.

---

## Contoh API Request

```http
GET /api/v1/projects/:projectId/retention?cohort_type=weekly&periods=8
Authorization: Bearer <token>
```
