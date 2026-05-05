# 🔍 Perangkat Scanner CLI

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![Tools](https://img.shields.io/badge/Tools-Bettercap%20%7C%20Nmap-orange?style=for-the-badge)](https://www.bettercap.org/)
[![OS](https://img.shields.io/badge/OS-Linux-E95420?style=for-the-badge&logo=linux)](https://ubuntu.com/)

**Perangkat Scanner CLI** adalah alat berbasis baris perintah (CLI) yang ditulis dalam bahasa Go untuk memindai perangkat yang terhubung dalam jaringan lokal (Wi-Fi/Ethernet). Alat ini menggabungkan kecepatan **Bettercap** untuk penemuan perangkat dan kekuatan **Nmap** untuk audit mendalam.

## ✨ Fitur Utama

- **Otomatis Root Escalation**: Program akan meminta akses `sudo` secara otomatis jika tidak dijalankan sebagai root.
- **Network Discovery**: Menggunakan `bettercap` untuk mendeteksi IP, MAC Address, Nama Perangkat, dan Vendor secara cepat.
- **Deep Scan**: Integrasi dengan `nmap -A` untuk melakukan audit mendalam terhadap target spesifik (OS detection, service version, dll).
- **Interaktif**: Antarmuka berbasis menu yang memudahkan pemilihan target.
- **Output XML**: Hasil deep scan disimpan ke dalam file `output.xml` untuk analisis lebih lanjut.

## ⚡ Quick Install (Linux Only)

Bagi pengguna Linux, Anda bisa langsung menginstal alat ini dengan perintah satu baris (one-liner) berikut:

```bash
curl -sSfL https://raw.githubusercontent.com/Billy-dev12/Scnanner_ip/main/install.sh | bash
```

*Perintah ini akan mendownload binary, memberikan izin eksekusi, dan memindahkannya ke `/usr/local/bin`.*

## 📋 Prasyarat

Sebelum menjalankan alat ini, pastikan Anda telah menginstal dependensi berikut:

1.  **Go** (Versi 1.21 atau lebih baru)
2.  **Bettercap** (`sudo apt install bettercap`)
3.  **Nmap** (`sudo apt install nmap`)
4.  **Linux OS** (Direkomendasikan karena memerlukan akses raw socket)

## 🚀 Cara Instalasi & Penggunaan

### 1. Clone Repositori
```bash
git clone https://github.com/username/Perangkat_go.git
cd Perangkat_go
```

### 2. Build Program
```bash
go build -o scanner main.go
```

### 3. Jalankan Program
Anda bisa langsung menjalankannya, program akan meminta password sudo jika diperlukan:
```bash
./scanner
```

Atau menggunakan `go run`:
```bash
sudo go run main.go
```

## 🛠️ Cara Kerja

1.  **Scanning**: Program menjalankan `bettercap` dalam mode silent untuk mengumpulkan daftar perangkat aktif di jaringan.
2.  **Parsing**: Output dari bettercap diproses menggunakan *Regular Expression* untuk mengekstrak informasi penting.
3.  **Interactive Selection**: Pengguna memilih nomor urut perangkat dari daftar yang muncul.
4.  **Audit**: Program menjalankan `nmap` dengan parameter `-A -Pn` pada target yang dipilih dan menampilkan hasilnya ke layar serta menyimpannya ke `output.xml`.

## ⚠️ Disclaimer

Alat ini dibuat untuk tujuan edukasi dan audit keamanan jaringan pribadi. Penggunaan alat ini pada jaringan orang lain tanpa izin adalah ilegal. Penulis tidak bertanggung jawab atas penyalahgunaan alat ini.

---
Dibuat dengan ❤️ menggunakan [Go](https://golang.org/).
