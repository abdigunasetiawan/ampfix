# AmpFix untuk Windows x64

Versi 1.1.2. Aplikasi pendamping XAMPP independen untuk Windows. Panduan dua bahasa ada di [START.txt](START.txt).

[Website dan demo](https://ampfix.vercel.app/) · [English quick start](START.txt) · [Downloads](https://github.com/abdigunasetiawan/ampfix/releases)

## Mulai

Jalankan di PowerShell setelah memeriksa [skrip peluncur](website/public/run/index.html).

```powershell
irm "https://ampfix.vercel.app/run/" | iex
```

Buka ampfix.exe dari [ZIP Windows x64](https://github.com/abdigunasetiawan/ampfix/releases/download/v1.1.2/ampfix-windows-amd64.zip) setelah diekstrak dengan klik dua kali. Gunakan panah atas/bawah atau tombol pilihan. Pilih bahasa, lalu ketik **A** dan tekan Enter. AmpFix memeriksa Apache, MySQL, PHP, dan izin Quit, menampilkan daftar perbaikan, lalu memperbaikinya setelah kamu ketik YA sekali. Klik Start di XAMPP Control Panel dan tekan Enter di AmpFix untuk memeriksa lagi. Kerusakan data MySQL (MY003) tidak diperbaiki otomatis.

Menu **1** memeriksa tanpa mengubah apa pun. Pemeriksaan membaca status port, pengaturan, dan bagian akhir log terbaru. Jika Apache atau MySQL belum aktif, coba tombol Start di XAMPP Control Panel dulu.

| Kode | Langkah berikutnya |
| --- | --- |
| AP010 atau MY010 | Nyalakan layanan yang dibutuhkan, lalu periksa lagi. |
| AP001 | Pilih menu 2, lihat port usulan dan konfirmasi hanya jika sesuai. |
| AP002 | Port HTTPS dipakai program lain. Tunjukkan nama aplikasinya saat meminta bantuan. |
| AP002 | Pilih S, tinjau port HTTPS seperti 8443 lalu mulai ulang Apache. Sertifikat tidak diubah. |
| PM002 | Mulai MySQL dari XAMPP lalu pilih P. Hanya konfigurasi satu server TCP lokal 127.0.0.1 yang didukung. |
| XC001 | Buka AmpFix sebagai administrator lalu pilih Q. Hanya akun Windows yang sedang login yang mendapat izin mengubah xampp-control.ini. Menu Q juga mengganti izin Everyone dari AmpFix 1.1.0. |
| MY001 | Cek apakah ada MySQL lain yang aktif. Menu A bisa memindahkan MySQL XAMPP ke port kosong mulai 3307 di mysql/bin/my.ini. Port database di proyek perlu disesuaikan sendiri. Jangan hapus berkas database. |
| MY003 | Log menunjukkan kemungkinan masalah penyimpanan. Simpan data asli. Jika MySQL tidak bisa dijalankan, lihat menu 9 bersama orang yang paham database. |
| PH001 | Jika proyekmu memerlukan MySQL, pilih menu 7. Baca perubahan dan ketik YA untuk mengaktifkan modul PHP. |

Menu B membatalkan perubahan HTTPS, port MySQL, port phpMyAdmin, atau izin xampp-control.ini. Menu R menyimpan laporan TXT berisi versi, kode dan status di folder AmpFix-Reports pada profil Windows. Kirim hanya laporan itu ketika meminta bantuan. Menu 6 mengubah bahasa.

## Koneksi PHP ke MySQL

Menu 7 memeriksa pengaturan MySQLi dan PDO MySQL pada php/php.ini. AmpFix menguji dua DLL lokal memakai php.exe -n tanpa menjalankan skrip proyek. Cadangan tersimpan dalam .ampfix/php di folder XAMPP. Setelah menyimpan, mulai ulang Apache dan coba proyek lagi. Menu 8 memulihkan cadangan jika pengaturan lain masih cocok. Jika pemeriksaan gagal, simpan berkas asli dan minta bantuan orang yang paham PHP. AmpFix tidak mengunduh DLL atau mengubah kata sandi.

## Menyelamatkan database

Jika MySQL berjalan normal, gunakan Ekspor di phpMyAdmin. Menu 9 ditujukan untuk XAMPP MariaDB yang gagal menyala. Gunakan hanya pada instalasi tepercaya di komputer pribadi dengan akun Windows sendiri. Tutup layanan MariaDB dan MySQL sebelum memulai. Jangan menjalankannya ulang sampai proses selesai.

1. Periksa jalur sumber, lokasi hasil dan perkiraan ruang kosong. Pastikan ada cadangan mandiri jika memungkinkan.
2. Ketik kata sandi root di prompt tersembunyi, atau Enter jika kosong. Dari terminal gunakan opsi --ask-password jika memakai kata sandi. Jangan mengetik kata sandi sebagai argumen. AmpFix mendukung kata sandi satu baris hingga 256 byte tanpa karakter kontrol, struktur mysql/data standar, dan nama database sederhana. Proses berhenti jika ada server MySQL atau MariaDB aktif di komputer atau berkas yang terkunci untuk penulisan.
3. Setelah konfirmasi, AmpFix memeriksa salinan dan menjalankan server sementara tanpa TCP pada salinan tersebut. Jika gagal dimulai, AmpFix dapat mencoba mode InnoDB 1 pada salinan baru. [Mode pemulihan MariaDB](https://mariadb.com/docs/server/server-usage/storage-engines/innodb/innodb-troubleshooting/innodb-recovery-modes) dapat melewatkan bagian data yang rusak.
4. Hasil ada di %LOCALAPPDATA%\AmpFix\Recovery dalam folder terpisah. recovered.sql dan checksum SHA-256 bersifat pribadi. Folder kerja bisa menyisakan salinan sementara jika proses terputus. Jangan unggah ke forum atau repositori.
5. File SQL dapat berisi prosedur, event, trigger dan data sensitif. Jangan mengeksekusi file dari sumber asing. Minta orang yang paham database memeriksa dan menguji hasil pada instalasi kosong yang terisolasi. Bandingkan tabel, jumlah baris dan isi penting. Checksum hanya memeriksa integritas file. Ekspor yang berhasil tidak menjamin semua data kembali.

## Batas dukungan

- Menu 2 mengubah satu port HTTP standar di apache/conf/httpd.conf dan ServerName yang cocok. Virtual host khusus, XAMPP Control Panel dan aplikasi yang mengacu ke port lama mungkin memerlukan penyesuaian sendiri.
- Cadangan HTTP di .ampfix/backups dalam folder XAMPP hanya berisi konfigurasi Apache beserta checksum. Menu 4 memulihkan konfigurasi. Cadangkan database dan proyek secara terpisah.
- Jika tersedia, AmpFix menjalankan httpd.exe -t untuk memeriksa sintaks saat mengubah atau memulihkan berkas. Hanya pilih instalasi tepercaya. Jalankan ulang Apache sendiri untuk mengecek hasil akhirnya.
- Diagnosis tidak menguji login atau menghentikan proses lain. Pendeteksian log terbatas pada 64 KiB terakhir log standar yang diubah dalam 24 jam terakhir. Menu 9 tidak memperbaiki server asli, menyalin akun atau mengimpor hasil secara otomatis.

- Menu S memerlukan satu situs HTTPS standar dan httpd.exe untuk validasi. Menu P hanya mengubah port phpMyAdmin, tidak mengubah akun. Simpan cadangan sendiri sebelum memakai alat ini pada proyek penting.
- Mulai 1.1.1, ZIP rilis dibangun oleh GitHub Actions dari kode di tag rilis. Periksa asalnya dengan `gh attestation verify ampfix-windows-amd64.zip -R abdigunasetiawan/ampfix`.
- Berkas Windows belum ditandatangani secara digital. Verifikasi SHA-256 ZIP dengan Get-FileHash dan cocokkan dengan berkas .sha256 dari rilis yang sama.

## Terminal

Di PowerShell, jalankan dari folder hasil ekstraksi.

~~~powershell
.\ampfix.exe fix --dry-run
.\ampfix.exe fix
.\ampfix.exe doctor --lang id
.\ampfix.exe doctor --path D:\xampp --json
.\ampfix.exe fix apache --port 8080 --dry-run
.\ampfix.exe backup
.\ampfix.exe backup list
.\ampfix.exe fix php --dry-run
.\ampfix.exe fix php
.\ampfix.exe php backup list
.\ampfix.exe mysql recover --dry-run
.\ampfix.exe mysql recover
.\ampfix.exe mysql recover --ask-password
.\ampfix.exe fix ssl --port 8443 --dry-run
.\ampfix.exe fix phpmyadmin --dry-run
.\ampfix.exe fix quit --dry-run
.\ampfix.exe quit restore
.\ampfix.exe mysql backup list
.\ampfix.exe report
.\ampfix.exe config set lang en
~~~

Preferensi bahasa disimpan di %APPDATA%\AmpFix\language. Opsi --lang berlaku sekali. Perintah doctor mengembalikan 0 jika tidak ada temuan tingkat error, 1 untuk error dan 2 untuk argumen atau lokasi yang tidak valid.

## Build lokal

Gunakan Windows x64, Go 1.23 atau lebih baru dan Node.js 24. Untuk ZIP, Go mengunduh versi yang tertulis di cli/go.mod jika belum ada. Skrip build menjalankan tes Go, menyiapkan release/ampfix.exe dan menaruh ZIP serta SHA-256 di website/public/downloads. Jalankan build CLI sebelum membangun situs.

~~~powershell
.\build.ps1
Set-Location website
npm.cmd ci
npm.cmd run build
npm.cmd run preview -- --host 127.0.0.1 --port 4321
~~~

Buka [landing page lokal](http://127.0.0.1:4321/). Untuk pengujian browser gunakan npm.cmd test dengan Chrome terpasang. Situs statis ada di website/dist dan dipublikasikan di Vercel. Lihat [roadmap](ROADMAP.md) untuk rencana lanjutan.

## Merilis versi baru

1. Tulis catatan di RELEASE.md. Jika ada berkas kode baru, tambahkan ke SOURCES.md.
2. Jalankan `.\prepare-release.ps1 1.1.2` dengan nomor versi baru. Skrip ini memperbarui semua nomor versi, membangun ZIP, dan menulis SHA-256 di skrip peluncur. Commit hasilnya.
3. Setelah tes lolos, push tag seperti v1.1.2. Workflow Release membangun ulang ZIP dan berhenti jika SHA-256 berbeda dari skrip peluncur. Jika sama, asalnya dicatat dan rilis diterbitkan.
4. Cocokkan ZIP dari rilis dengan `gh attestation verify`, lalu push commit yang sama ke main.

Mulai 1.1.2, siapa pun bisa memeriksa rilis dengan membangunnya sendiri: buka kode di tag rilis, jalankan `.\build.ps1`, lalu bandingkan SHA-256 yang ditampilkan.

## Pengujian kompatibilitas

- XAMPP 8.1.25 portable Windows, konfigurasi dari arsip resmi. Diagnosis dan pratinjau HTTP diuji pada konfigurasi contoh. Pratinjau HTTPS memerlukan ServerRoot yang sesuai dengan lokasi ekstraksi.
- XAMPP 8.2.12 Windows, instalasi lokal dengan PHP 8.4.25. Diagnosis dan pratinjau bersifat baca saja. Pengujian yang menulis memakai salinan dan data buatan.
- PHP 8.2.12 dan 8.4.25, Apache 2.4.58, MariaDB 10.4.32. Jalankan tes integrasi database dari PowerShell 7 di direktori proyek dengan ./tests/recovery.ps1 -Executable (Resolve-Path release/ampfix.exe).Path. Hentikan layanan MariaDB milik sendiri lebih dahulu. Tes membuat instance sementara dari biner XAMPP lokal dan data sintetis.
- Menu A, menu Q, dan pemindahan port MySQL diuji pada konfigurasi contoh, belum pada instalasi XAMPP asli.
- GitHub Actions menguji CLI Windows pada push dan Vercel membangun situs dari folder website di cabang main. ZIP dan checksum di situs berasal dari GitHub Releases.

## Lisensi

Dibuat oleh [Abdi Guna Setiawan](https://abdi-dev.my.id/). Hak cipta © 2026 Abdi Guna Setiawan.

AmpFix adalah perangkat lunak open source dengan lisensi [GPL-3.0](LICENSE). Kamu boleh memakai, mempelajari, mengubah, dan membagikannya. Jika membagikan versi turunannya, kode sumbernya harus ikut dibuka dengan lisensi yang sama. AmpFix disediakan tanpa jaminan.

Nama dan logo XAMPP, Windows, PowerShell, ChatGPT, Claude, Gemini, serta merek lain di website adalah milik pemiliknya masing-masing dan tidak termasuk dalam lisensi ini.
