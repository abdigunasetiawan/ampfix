export const guides = {
  AP001: {
    id: ['Port Apache sudah dipakai', 'Apache menampilkan situs proyekmu di browser. Port adalah nomor pintu masuk ke situs itu. Jika aplikasi lain memakai pintu yang sama, Apache bisa gagal menyala.',
      'Buka AmpFix dan periksa nama aplikasi yang sedang memakai port. Jika kamu tidak mengenalinya, jangan hentikan proses tersebut.',
      'Jika konflik terjadi pada port HTTP, hentikan Apache lewat XAMPP Control Panel. Buka menu perbaikan Apache dan periksa usulan port baru.',
      'Setujui hanya jika perubahan sesuai. Nyalakan lagi Apache, lalu buka alamat baru di browser. Contohnya, gunakan http://localhost:8080/nama-proyek/ jika port barunya 8080.',
      'Jika yang bermasalah adalah HTTPS atau port 443, minta bantuan orang yang paham XAMPP untuk mengecek pengaturan SSL.'],
    en: ['Apache port already in use', 'Apache serves your project in the browser. A port works like a numbered door to your site. Apache may fail to start if another app is using that door.',
      'Open AmpFix and check which app is using the port. Leave unfamiliar processes running.',
      'For an HTTP conflict, stop Apache in the XAMPP Control Panel. Open the Apache repair menu and review the proposed port.',
      'If the change looks right, confirm it. Start Apache again and open the new address. For example, use http://localhost:8080/project/ if the new port is 8080.',
      'For HTTPS or port 443, ask someone who knows XAMPP to check the SSL settings.']
  },
  AP002: {
    id: ['Port HTTPS Apache sedang dipakai', 'HTTPS memakai port tersendiri, biasanya 443. Gunakan menu S jika muncul AP002.',
      'Periksa lokasi XAMPP dan port usulan. Tekan Enter untuk mencoba 8443. Ketik YA untuk menyimpan jika sesuai.',
      'Mulai ulang Apache. Coba https://localhost:8443/ jika memilih 8443. Jika browser memperingatkan tentang sertifikat, minta bantuan orang yang paham XAMPP.',
      'Untuk membatalkan perubahan pilih B lalu 1 dan pilih ID cadangan.'],
    en: ['Apache HTTPS port in use', 'HTTPS uses a separate port, usually 443. Choose S for AP002.',
      'Check the XAMPP location and proposed port. Press Enter to try 8443. Type YES to save if appropriate.',
      'Restart Apache. Try https://localhost:8443/ if you chose 8443. If the browser warns about the certificate, ask someone who knows XAMPP.',
      'To undo, choose B, then 1 and select your backup ID.']
  },
  PM002: {
    id: ['Port phpMyAdmin berbeda dari MySQL', 'phpMyAdmin perlu terhubung ke port database yang benar.',
      'Jalankan MySQL dari XAMPP Control Panel. Periksa lagi melalui menu 1. Jika PM002 masih muncul, pilih P.',
      'Bandingkan port baru dengan port MySQL. Ketik YA jika cocok. AmpFix hanya mengubah port phpMyAdmin pada konfigurasi lokal yang didukung.',
      'Buka kembali phpMyAdmin. Untuk membatalkan perubahan, pilih B lalu 2 dan pilih cadangan.'],
    en: ['phpMyAdmin and MySQL ports differ', 'phpMyAdmin needs the correct port to reach your database.',
      'Start MySQL from XAMPP Control Panel and run option 1 again. If PM002 remains, choose P.',
      'Compare the proposed port with MySQL. If it matches, type YES. AmpFix only changes the phpMyAdmin port on supported local configurations.',
      'Reopen phpMyAdmin. To undo, choose B, then 2 and select a backup.']
  },
  MY001: {
    id: ['Port MySQL sudah dipakai', 'MySQL menyimpan data aplikasi. Jika ada dua layanan database yang memakai nomor port yang sama, salah satunya bisa gagal menyala.',
      'Buka AmpFix dan catat nama aplikasi serta nomor port yang muncul. Port bawaan MySQL biasanya 3306.',
      'Cek apakah kamu sudah menjalankan database lain, misalnya dari instalasi XAMPP kedua.',
      'Jika itu layanan milikmu yang sudah tidak dipakai, hentikan dari panel aplikasi asalnya. Jika masih dipakai atau ragu, pilih menu A supaya AmpFix memindahkan MySQL XAMPP ke port lain, misalnya 3307.',
      'Nyalakan MySQL dari XAMPP Control Panel, lalu tekan Enter di AmpFix untuk menyesuaikan phpMyAdmin. Ubah juga port database di proyekmu.',
      'Untuk membatalkan perubahan, pilih B lalu 4. Jangan hapus atau timpa folder mysql/data.'],
    en: ['MySQL port already in use', 'MySQL stores your app data. If two database services share a port, one may fail to start.',
      'Open AmpFix and note the app name and port number. The default MySQL port is usually 3306.',
      'Check for another running database, for instance a second XAMPP installation.',
      'If you own the other service and no longer need it, stop it from its own control panel. If you still need it or are unsure, choose option A to move XAMPP MySQL to another port, such as 3307.',
      'Start MySQL from the XAMPP Control Panel, then press Enter in AmpFix to match phpMyAdmin. Change the database port in your projects too.',
      'To undo the change, choose B, then 4. Keep the mysql/data folder intact.']
  },
  MY003: {
    id: ['MySQL mencatat masalah penyimpanan', 'Catatan MySQL menunjukkan masalah saat membaca atau menulis data. Pesan lama juga bisa muncul, jadi cek waktu kejadiannya.',
      'Di XAMPP Control Panel, buka Logs di baris MySQL. Bandingkan waktu pesan dengan waktu MySQL gagal menyala.',
      'Jangan hapus berkas di folder mysql/data atau menimpanya dengan folder backup bawaan.',
      'Jika MySQL masih bisa menyala, gunakan Ekspor di phpMyAdmin. Jika gagal menyala, pastikan MySQL sudah berhenti. Pilih menu 9 di AmpFix pada komputer pribadi.',
      'Periksa lokasi data dan kebutuhan ruang. AmpFix mengekspor dari salinan. Ketik kata sandi root di kolom tersembunyi pada terminal, atau tekan Enter jika kosong. Jangan bagikan kata sandi.',
      'File SQL bisa berisi data pribadi dan hasilnya mungkin tidak lengkap. Minta orang yang paham database menguji impor di instalasi kosong yang terpisah. Bandingkan tabel dan jumlah baris sebelum memakai hasilnya.'],
    en: ['MySQL logged a storage problem', 'MySQL reported a problem reading or writing data. Logs can include older entries, so check the time first.',
      'Open Logs on the MySQL row of the XAMPP Control Panel. Compare the message time with the failed start.',
      'Keep all files in mysql/data intact. Avoid replacing them with the bundled backup folder.',
      'If MySQL starts, use Export in phpMyAdmin. Otherwise keep MySQL stopped and choose option 9 in AmpFix on a private computer.',
      'Review the source and storage requirements. AmpFix exports from a copy. Enter the root password at the hidden terminal prompt, or press Enter for a blank password. Keep passwords private.',
      'The SQL file can hold private information and may be incomplete. Ask someone who knows databases to test it on a separate empty installation, checking the tables and row counts.']
  },
  PH001: {
    id: ['PHP belum siap terhubung ke MySQL', 'MySQLi dan PDO MySQL adalah dua modul PHP yang sering dipakai untuk membaca data proyek.',
      'Jika proyekmu memakai MySQL, pilih menu 7. Pastikan lokasi XAMPP benar, lalu periksa modul yang akan diaktifkan.',
      'Ketik YA untuk melanjutkan. AmpFix menguji modul dan menyimpan cadangan php.ini sebelum mengubahnya. Catat ID cadangan.',
      'Mulai ulang Apache dari XAMPP Control Panel. Coba kembali proyekmu. Untuk membatalkan perubahan, pilih menu 8 dan ID yang tadi dicatat.'],
    en: ['PHP is missing MySQL support', 'MySQLi and PDO MySQL are two PHP modules often used to access project data.',
      'If your project uses MySQL, choose option 7. Check the XAMPP folder and review the modules to enable.',
      'Type YES to continue. AmpFix tests the modules and backs up php.ini before editing. Keep the backup ID.',
      'Restart Apache from XAMPP Control Panel. Try your project again. To undo the change, choose option 8 and select that backup ID.']
  },
  XC001: {
    id: ['Error saat Quit XAMPP', 'XAMPP menyimpan pengaturan ke xampp-control.ini saat kamu klik Quit. Jika Windows tidak mengizinkannya, muncul pesan "Access is denied".',
      'Buka PowerShell sebagai administrator, jalankan AmpFix, lalu pilih menu Q.',
      'Periksa nama akun dan lokasi berkasnya, lalu ketik YA. AmpFix hanya memberi akunmu izin mengubah xampp-control.ini. Pilih Q juga jika kamu pernah memakainya di versi 1.1.0, karena versi itu memberi izin ke semua akun.',
      'Buka XAMPP Control Panel dan klik Quit lagi. Untuk membatalkan perubahan, pilih B lalu 3.'],
    en: ['XAMPP shows an error on Quit', 'XAMPP saves its settings to xampp-control.ini when you click Quit. If Windows blocks that, you see an "Access is denied" message.',
      'Open PowerShell as administrator, run AmpFix and choose option Q.',
      'Check the account name and file location, then type YES. AmpFix lets only your account edit xampp-control.ini. Choose Q again if you used it in version 1.1.0, which gave every account access.',
      'Open XAMPP Control Panel and click Quit again. To undo the change, choose B, then 3.']
  }
} as const
export type Language = 'en' | 'id'
export type Code = keyof typeof guides
