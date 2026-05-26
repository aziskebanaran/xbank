# 🏛️ XBank -  Engine

XBank adalah *Satelit Node* berbasis UTXO untuk ekosistem BVM. Engine ini dirancang untuk melakukan sinkronisasi blok penuh (Full Sync) secara independen dari Core, memberikan akses data cepat untuk dompet lokal Anda.

## 🚀 Fitur Utama
* **Full Block Synchronizer:** Menyedot data blok dari BVM Core langsung ke LevelDB lokal.
* **UTXO-Based Ledger:** Mengelola kepingan aset secara atomik dan efisien.
* **Sultan Engine Gateway:** API Gateway lokal untuk akses data saldo dan riwayat transaksi super cepat.
* **Identitas Terintegrasi:** Terhubung langsung dengan Radar Nexus untuk resolusi username.

## 🛠️ Instalasi & Build

Pastikan Anda memiliki [Go](https://go.dev/) terinstal, lalu jalankan perintah berikut:

```bash
# Unduh dependensi
make deps

# Build seluruh suite
make build

📜 Cara Penggunaan

​1. Menjalankan Gateway (xbankd)
​Jalankan daemon agar sinkronisasi berjalan di latar belakang:

make run-daemon
 atau
 ./xbankd

2. Menggunakan CLI (xbank)
​Setelah daemon berjalan, Anda bisa berinteraksi melalui CLI:
​
# Membuat Wallet:

  ./xbank create [username]

$ Cek Saldo:

  ./xbank balance

# Kirim Aset (UTXO):

  ./xbank send --to [address] --amount [jumlah]

# Riwayat Transaksi:

  ./xbank history


🏗️ Arsitektur Data
​Storage: Menggunakan LevelDB yang disimpan di ./data/blockchain_db.
​API Gateway: Berjalan di localhost:9095.
​Core Sync: Melakukan polling ke localhost:8080 untuk memastikan data lokal selalu terbarukan.
​Dibuat untuk ekosistem BVM. "Amunisi kepingan UTXO sah berhasil menembus gerbang Router L1 Core!"
