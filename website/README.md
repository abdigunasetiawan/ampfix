# AmpFix Web

Halaman statis berbahasa Indonesia dan Inggris untuk pengguna AmpFix di Windows. Halaman utama memakai Bahasa Indonesia. Rute /id/ dan /en/ menyediakan panduan AP001, AP002, MY001, MY003, PH001, dan PM002 dalam masing-masing bahasa.

## Menjalankan situs

Dari folder website, gunakan Node.js 24 dan npm.

```powershell
npm.cmd ci
npm.cmd run dev
```

Buka alamat localhost yang dicetak oleh Astro. Vercel membangun folder website dari main dan menerbitkannya di https://ampfix.vercel.app/.

## Build dan pengujian

Unduhan mengarah langsung ke GitHub Releases. Nomor versi berasal dari package.json. prepare-release.ps1 di folder utama memperbaruinya bersama versi dan checksum di public/run/index.html.

```powershell
npm.cmd test
npm.cmd run preview
```

Pengujian membutuhkan Google Chrome lokal. Playwright menjalankan situs hasil build melalui server sementara di 127.0.0.1, memeriksa animasi beserta tombol jeda dan slider, tombol salin, tema, navigasi dua bahasa, lebar halaman, serta tujuan tautan ZIP dan checksum. Tangkapan layar disimpan di .screens/. Jalankan ulang build setelah setiap pembaruan paket unduhan.

## Pemeliharaan

- src/pages/[...path].astro memuat halaman utama dan navigasi dua bahasa. Sesuaikan nomor versi dengan rilis CLI.
- src/Demo.astro memuat animasi contoh di halaman utama. Sesuaikan teksnya dengan keluaran CLI.
- src/Mistakes.astro memuat bagian Kesalahan Pemula. src/QuitError.astro memuat error saat Quit. Tampilan XAMPP ada di src/Xampp.astro, pemutar animasi di src/Player.astro.
- Jam, tanggal, waktu log, dan baterai di ilustrasi mengikuti komputer pengunjung (src/Taskbar.astro).
- src/Safety.astro memuat prompt untuk memeriksa keamanan lewat AI. Jaga isinya tetap netral.
- src/menu.ts harus sama dengan daftar menu di cli/menu.go.
- src/guides.ts memuat panduan sesuai kode diagnosis.
- src/style.css memuat gaya dan aturan responsif.
- scripts/pixels.mjs menghasilkan ilustrasi PNG secara lokal. Jalankan `node scripts/pixels.mjs` jika desain piksel diubah.
