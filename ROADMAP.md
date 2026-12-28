# AmpFix 1.1.2

Versi Windows x64 menyediakan perbaikan otomatis (menu A), perbaikan izin Quit XAMPP (menu Q), menu panah dan pintasan, laporan diagnosis tanpa log, perbaikan port HTTP dan HTTPS, MySQLi dan PDO MySQL, sinkronisasi port phpMyAdmin, serta penyelamatan SQL dari salinan MariaDB dengan atau tanpa kata sandi root. Lihat [README](README.md) untuk hasil uji dan batas penggunaan.

## Temuan riset

Perbandingan ini berdasarkan dokumentasi publik. Program belum diuji langsung.

| Proyek | Fitur yang didokumentasikan | Implikasi bagi desain |
| --- | --- | --- |
| [0xp47/XAMPP-Repair-Tool](https://github.com/0xp47/XAMPP-Repair-Tool) | CLI Batch dan PowerShell untuk Apache dan MySQL, konflik port, penghentian proses otomatis, snapshot dan pemulihan | Tampilkan pemilik port dan dampak tindakan. Jangan hentikan aplikasi lain secara otomatis. |
| [mhd-shofwan/mysql-repair-tools](https://github.com/mhd-shofwan/mysql-repair-tools) | Skrip Batch untuk MySQL, konfigurasi my.ini dan cadangan bertanggal | Tampilkan lokasi cadangan dan sediakan cara mengembalikannya. |
| [ebubekirbastama/xampp-mysql-auto-repair](https://github.com/ebubekirbastama/xampp-mysql-auto-repair) | Pemeriksaan port 3306, PID, konfirmasi dan cadangan sebelum perbaikan | Deteksi port dari konfigurasi aktual, termasuk instalasi di luar C:\xampp. |
| [zamanusta/xampp-mysql-recovery](https://github.com/zamanusta/xampp-mysql-recovery) | Mengarsipkan data lama dan membangun ulang direktori dari backup bawaan | Pisahkan pemulihan data dari perbaikan konfigurasi. Uji pada salinan terisolasi. |

Rujukan resmi untuk [masalah XAMPP Windows](https://www.apachefriends.org/faq_windows.html) dan [versi komponen XAMPP](https://www.apachefriends.org/download.html).

## Pengembangan selanjutnya

- Perluas pengujian ke versi MariaDB lain dan konfigurasi kampus yang memakai beberapa virtual host.
- Evaluasi penandatanganan digital untuk distribusi Windows.
- Pertahankan ekspor SQL terpisah dari pemulihan ke server aktif. Jangan menimpa data asli secara otomatis.
