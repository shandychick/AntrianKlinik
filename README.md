# Sistem Antrian Pasien Klinik (Go)

Program CLI sederhana pakai bahasa **Go** buat ngatur antrean pasien klinik berdasarkan prioritas tingkat penyakit dan urutan kedatangan. Dibuat untuk Tugas Besar Algoritma Pemrograman (pakai array statis, tanpa OOP/library luar).

## Fitur Utama
- **CRUD Pasien:** Tambah, ubah, hapus, dan tampilkan data pasien (ada 4 data awal buat demo).
- **Pencarian:** Sequential Search (ID & nama) dan Binary Search (ID).
- **Pengurutan:** Selection Sort (umur) dan Insertion Sort (ID), bisa menaik & menurun.
- **Antrean Prioritas:** **berat (3) > sedang (2) > ringan (1)**. Kalau tingkatnya sama, yang datang lebih awal dipanggil duluan.

## Cara Menjalankan
1. Pastikan Go sudah terinstal di komputer.
2. Clone repo lalu masuk ke foldernya:
   ```bash
   git clone [https://github.com/shandychick/TUBES_AntrianKlinik.git](https://github.com/shandychick/TUBES_AntrianKlinik.git)
   cd TUBES_AntrianKlinik
