# Contoh pemakaian guaiva **OPSIONAL**

Pastikan guaiva sudah berjalan dengan `start.ps1`. Jalankan perintah berikut dari folder utama proyek:

    powershell -ExecutionPolicy Bypass -File .\seed\setup.ps1

Script memakai distro WSL default. Untuk memilih distro tertentu, gunakan `-Distro`, dan untuk mengganti port Windows (default `8080`), gunakan `-WindowsPort`:

    powershell -ExecutionPolicy Bypass -File .\seed\setup.ps1 -Distro Ubuntu -WindowsPort 8081

Pastikan `python3` tersedia di distro dan port `3000` di distro serta port Windows yang dipilih tidak sedang digunakan. Contoh web dapat dibuka di `http://localhost:3000` dan melalui penerusan port di `http://localhost:8080` (atau port yang dipilih).

| Menu | Yang akan tampil |
|---|---|
| Port aktif | Port 3000 (python3) |
| Penerusan port | 8080 ke port 3000 (default) |
| Crontab | contoh-catat, contoh-kerja, contoh-windows (nonaktif) |

Untuk menghapus tugas, penerusan port, dan data contoh:

    powershell -ExecutionPolicy Bypass -File .\seed\cleanup.ps1

Jalankan `cleanup.ps1` sebelum `setup.ps1` lagi. Script setup menolak berjalan jika contoh masih terpasang.
