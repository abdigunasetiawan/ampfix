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

Unduhan mengarah langsung ke GitHub Releases. Saat merilis versi baru, perbarui versi dan checksum peluncur public/run/index.html serta tautan unduhan di halaman Astro.

```powershell
npm.cmd test
npm.cmd run preview
```

Pengujian membutuhkan Google Chrome lokal. Playwright menjalankan situs hasil build melalui server sementara di 127.0.0.1, memeriksa alur demo, navigasi dua bahasa, lebar halaman, serta tujuan tautan ZIP dan checksum. Tangkapan layar disimpan di .screens/. Jalankan ulang build setelah setiap pembaruan paket unduhan.

## Pemeliharaan

- src/pages/[...path].astro memuat halaman utama, demo, dan navigasi dua bahasa. Sesuaikan nomor versi dengan rilis CLI.
- src/guides.ts memuat panduan sesuai kode diagnosis.
- src/style.css memuat gaya dan aturan responsif.
- scripts/pixels.mjs menghasilkan ilustrasi PNG secara lokal. Jalankan `node scripts/pixels.mjs` jika desain piksel diubah.
