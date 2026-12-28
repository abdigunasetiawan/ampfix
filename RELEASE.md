## Lebih mudah diperiksa

Cara kerja AmpFix sama dengan 1.1.1.

- ZIP sekarang selalu sama untuk kode yang sama. Buka kode di tag ini, jalankan `.\build.ps1`, lalu bandingkan SHA-256-nya dengan berkas di bawah.
- Skrip peluncur, README, dan ZIP di tag ini memakai versi yang sama.
- Prompt pemeriksaan di website menautkan kode versi ini, supaya AI tidak membaca salinan lama.

**Pernah memakai menu Q atau A di 1.1.0?** Buka PowerShell sebagai administrator, jalankan AmpFix, lalu pilih **Q** untuk mengganti izin Everyone.

Mulai dari menu **A** dengan `irm "https://ampfix.vercel.app/run/" | iex` di PowerShell sebagai administrator. Atau ekstrak ZIP dan buka **ampfix.exe**.

## English

AmpFix works the same as 1.1.1. The same code now always gives the same ZIP: check out this tag, run `.\build.ps1` and compare the SHA-256. The launcher, README and ZIP at this tag use the same version. If you used option Q or A in 1.1.0, run AmpFix as administrator and choose **Q** to replace the Everyone permission.

## Catatan / Notes

Periksa asal ZIP dengan `gh attestation verify ampfix-windows-amd64.zip -R abdigunasetiawan/ampfix`. Menu A, menu Q, dan pemindahan port MySQL diuji pada konfigurasi contoh, belum pada instalasi XAMPP asli. Berkas Windows ini belum ditandatangani. / Options A and Q and the MySQL port change were tested on sample configurations, not yet on a real XAMPP installation. This Windows build is unsigned.
