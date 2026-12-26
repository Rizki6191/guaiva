<h1 align="center"><img src="app/web/img/logo.svg" width="48" alt="Logo guaiva" align="center">&nbsp;guaiva</h1>
<p align="center">Pengelola WSL lokal untuk Windows, dibuat dengan Go dan Bootstrap 5.</p>

## Deskripsi
**guaiva** adalah dasbor web untuk distro WSL yang sudah terpasang: melihat statusnya, mengatur port, dan menjadwalkan perintah. guaiva tidak memasang atau mendaftarkan distro dan tidak mengatur disk.

## Fungsi
| Menu | Kegunaan |
|---|---|
| WSL | Melihat distro, membuka Terminal, Explorer, atau project VS Code terakhir, dan mengatur HTTP proxy |
| Port aktif | Melihat port yang listen di Windows dan distro yang Running, serta mematikan prosesnya |
| Penerusan port | Meneruskan port Windows ke WSL dengan aturan firewall otomatis, bisa aktif saat logon |
| Crontab | Membuat, mengedit, menjalankan, mengaktifkan, dan menonaktifkan tugas terjadwal |

## Screenshot

| WSL | Port aktif |
| --- | --- |
| ![WSL](docs/screenshots/Screenshot%202026-12-26%20160926.png) | ![Port aktif](docs/screenshots/Screenshot%202026-12-26%20160958.png) |

| Penerusan port | Crontab |
| --- | --- |
| ![Penerusan port](docs/screenshots/Screenshot%202026-12-26%20161010.png) | ![Crontab](docs/screenshots/Screenshot%202026-12-26%20161023.png) |

## Cara Menjalankan
yang dibutuhkan
 - Windows 11, WSL, dan Docker Desktop.
 
Buka PowerShell sebagai Administrator di folder ini:

    powershell -ExecutionPolicy Bypass -File .\start.ps1

Buka http://localhost:8088

## Cara Mematikan
Hapus aturan port dan tugas dari web, lalu:

    Stop-ScheduledTask guaiva-agent
    Unregister-ScheduledTask guaiva-agent -Confirm:$false
    docker compose down

## Arsitektur
- Container (docker compose): tampilan web dan proxy API, sekaligus membangun `bin/guaiva.exe`.
- Agent `guaiva.exe` di Windows (127.0.0.1:7788): menjalankan wsl, netsh, dan schtasks, yang tidak bisa dilakukan dari container Linux.

`docker compose up -d --build` saja hanya menyalakan web. `start.ps1` juga memasang agent agar otomatis jalan saat logon.

## Konfigurasi token
`start.ps1` membuat `.env` secara otomatis jika belum ada, dengan nilai acak untuk `GUAIVA_TOKEN`. Token ini dipakai sebagai rahasia bersama untuk mengautentikasi permintaan API antara container web dan agent Windows; token dikirim sebagai header internal `X-Token` dan diverifikasi agent. Ini bukan login untuk pengguna web.

`.env.example` adalah template, bukan file konfigurasi yang dibaca otomatis. Biasanya Anda tidak perlu menyalinnya karena `start.ps1` membuat `.env`. Jika membuat `.env` sendiri, salin dari `.env.example` lalu ganti nilai contoh dengan token acak sebelum menjalankan Docker Compose. Jangan bagikan atau commit `.env`; file tersebut diabaikan oleh Git.

## Struktur
    app/                kode Go dan app/web/
    docs/screenshots/   screenshot untuk README
    docker-compose.yml, Dockerfile, start.ps1, .env.example

`.env` (token), `data.json` (aturan port dan tugas), dan `bin/` dibuat saat aplikasi dipakai.

## Format Cron
`*/n * * * *`, `m * * * *`, `m */n * * *`, `m h * * *`, `m h * * 1-5`, `m h d * *`

## Kustomisasi
- Warna dan font: `app/web/theme.css`
- Logo: `app/web/img/logo.svg` dan `app/web/img/distro/`
- Ikon: `app/web/img/icon/`

Setelah mengubah file, jalankan ulang `start.ps1` lalu tekan Ctrl+F5.

##  Aset
Semua aset berasal dari **open-source**

| Aset | Sumber |
|---|---|
| `app/web/img/*` | https://www.svgrepo.com |
| `docs/screenshots/*` | saya sendiri | 
| [Bootstrap 5.3.3](https://getbootstrap.com) (termasuk Popper), via jsDelivr | https://getbootstrap.com |
| [Plus Jakarta Sans](https://fonts.google.com/specimen/Plus+Jakarta+Sans), via Google Fonts | https://fonts.google.com/specimen/Plus+Jakarta+Sans |

## Catatan
- Agent berjalan sebagai Administrator, jadi terminal dan VS Code yang dibuka ikut elevated.
- Proxy berlaku untuk login shell baru di distro.
- Port WSL hanya terbaca dari distro yang sedang Running.

