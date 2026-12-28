// Same order and wording as choices in cli/menu.go. check.mjs compares them.
export const menu = [
  ['A', 'Periksa dan perbaiki otomatis (mulai di sini)', 'Check and fix automatically (start here)'],
  ['1', 'Periksa saja, tanpa mengubah', 'Check only, no changes'],
  ['Q', 'Perbaiki error saat Quit XAMPP (XC001)', 'Fix the XAMPP Quit error (XC001)'],
  ['2', 'Ganti port Apache (AP001)', 'Change Apache port (AP001)'],
  ['S', 'Ganti port HTTPS (AP002)', 'Change HTTPS port (AP002)'],
  ['P', 'Samakan port phpMyAdmin (PM002)', 'Match phpMyAdmin port (PM002)'],
  ['7', 'Aktifkan koneksi PHP ke MySQL (PH001)', 'Enable PHP support for MySQL (PH001)'],
  ['9', 'Selamatkan data MySQL ke file SQL', 'Rescue MySQL data to an SQL file'],
  ['R', 'Simpan laporan untuk asisten lab', 'Save report for your lab assistant'],
  ['3', 'Cadangkan pengaturan Apache', 'Back up Apache settings'],
  ['4', 'Pulihkan pengaturan Apache', 'Restore Apache settings'],
  ['8', 'Pulihkan pengaturan PHP', 'Restore PHP settings'],
  ['B', 'Batalkan perubahan HTTPS, MySQL, phpMyAdmin, atau izin Quit', 'Undo HTTPS, MySQL, phpMyAdmin or Quit changes'],
  ['5', 'Pilih folder XAMPP', 'Choose XAMPP folder'],
  ['6', 'Bahasa / Language', 'Bahasa / Language'],
  ['0', 'Keluar', 'Exit']
]
