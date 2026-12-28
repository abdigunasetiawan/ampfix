## Lebih aman

- Menu **Q** dan **A** sekarang hanya memberi akun Windows yang sedang login izin mengubah xampp-control.ini. Versi 1.1.0 memberi izin itu ke semua akun (Everyone).
- **Pernah memakai menu Q atau A di 1.1.0?** Buka PowerShell sebagai administrator, jalankan AmpFix, lalu pilih **Q** untuk mengganti izin Everyone.
- ZIP dibangun oleh GitHub Actions dari kode di tag ini. Buktinya bisa diperiksa dengan `gh attestation verify ampfix-windows-amd64.zip -R abdigunasetiawan/ampfix`.

Mulai dari menu **A** dengan `irm "https://ampfix.vercel.app/run/" | iex` di PowerShell sebagai administrator. Atau ekstrak ZIP dan buka **ampfix.exe**.

## English

- Options **Q** and **A** now let only the signed-in Windows account edit xampp-control.ini. Version 1.1.0 gave that access to Everyone.
- **Used option Q or A in 1.1.0?** Run AmpFix from PowerShell as administrator and choose **Q** to replace the Everyone permission.
- GitHub Actions builds the ZIP from the code at this tag. Check it with the `gh attestation verify` command above.

## Catatan / Notes

Menu A, menu Q, dan pemindahan port MySQL diuji pada konfigurasi contoh, belum pada instalasi XAMPP asli. Berkas Windows ini belum ditandatangani. / Options A and Q and the MySQL port change were tested on sample configurations, not yet on a real XAMPP installation. This Windows build is unsigned.
