#!/bin/bash

# --- KONFIGURASI JALUR ---
STATE_REPO="$HOME/bvm-state"
NEXUS_DB="$HOME/bvm-nexus/data_nexus/blockchain_db"
CORE_DB="$HOME/bvm-alt-node/data/blockchain_db"
APPS_DB="$HOME/bvm-alt-node/data/apps_storage"

echo "🛑 [STOP] Menghentikan semua unit untuk melepas file LOCK..."
pkill -9 -f nexusd
pkill -9 -f bvm
sleep 2

echo "📦 [COLLECT] Menyalin database ke folder arsip..."
# Buat folder jika belum ada
mkdir -p $STATE_REPO/nexus/blockchain_db
mkdir -p $STATE_REPO/core/blockchain_db
mkdir -p $STATE_REPO/core/apps_storage

# Sinkronisasi folder (menggunakan rsync agar efisien)
rsync -av --delete --exclude 'LOCK' --exclude 'LOG' "$NEXUS_DB/" "$STATE_REPO/nexus/blockchain_db/"
rsync -av --delete --exclude 'LOCK' --exclude 'LOG' "$CORE_DB/" "$STATE_REPO/core/blockchain_db/"
rsync -av --delete --exclude 'LOCK' --exclude 'LOG' "$APPS_DB/" "$STATE_REPO/core/apps_storage/"

echo "🛡️ [CLEAN] Memastikan tidak ada file LOCK yang terbawa..."
find $STATE_REPO -name "LOCK" -delete
find $STATE_REPO -name "*.lock" -delete

echo "📡 [PUSH] Mengirim State Global ke GitHub Privat..."
cd "$STATE_REPO"
git add .
# Ambil tinggi blok terakhir dari log sebagai pesan commit
LATEST_HEIGHT=$(grep -oE "Height #[0-9]+" $HOME/bvm-alt-node/core.log | tail -1 || echo "State-Update")
git commit -m "Sync: $LATEST_HEIGHT"
git push origin main

echo "---------------------------------------"
echo "✅ MISI SELESAI! Database mendarat di Awan."
