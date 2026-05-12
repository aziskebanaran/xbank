#!/bin/bash

# --- KONFIGURASI JALUR ---
STATE_REPO="$HOME/bvm-state"
NEXUS_DB="$HOME/bvm-nexus/data_nexus/blockchain_db"
CORE_DB="$HOME/bvm-alt-node/data/blockchain_db"
# Pastikan jalur ini sesuai dengan lokasi bvm-alt-node Jenderal
APPS_DB="$HOME/bvm-alt-node/data/apps_storage"

echo "🛑 [STOP] Menghentikan unit..."
pkill -9 -f nexusd
pkill -9 -f bvm
sleep 2

echo "📦 [COLLECT] Menyalin database..."
mkdir -p "$STATE_REPO/nexus/blockchain_db"
mkdir -p "$STATE_REPO/core/blockchain_db"

# Sinkronisasi Database Utama
rsync -av --delete --exclude 'LOCK' --exclude 'LOG' "$NEXUS_DB/" "$STATE_REPO/nexus/blockchain_db/"
rsync -av --delete --exclude 'LOCK' --exclude 'LOG' "$CORE_DB/" "$STATE_REPO/core/blockchain_db/"

# Cek folder Apps sebelum menyalin agar tidak error
if [ -d "$APPS_DB" ]; then
    mkdir -p "$STATE_REPO/core/apps_storage"
    rsync -av --delete --exclude 'LOCK' --exclude 'LOG' "$APPS_DB/" "$STATE_REPO/core/apps_storage/"
else
    echo "⚠️ [WARN] Folder apps_storage tidak ditemukan, melewati..."
fi

echo "🛡️ [CLEAN] Menghapus file LOCK..."
find "$STATE_REPO" -name "LOCK" -delete

echo "📡 [PUSH] Mengirim ke GitHub..."
cd "$STATE_REPO"
git add .
# Ambil pesan commit dari log
MSG=$(grep -oE "Height #[0-9]+" $HOME/bvm-alt-node/core.log | tail -1 || echo "State-Update")
git commit -m "Sync: $MSG"

# Taktik Otomatis: Kirim ke cabang mana pun yang aktif (master atau main)
CURRENT_BRANCH=$(git branch --show-current)
git push origin "$CURRENT_BRANCH"

echo "---------------------------------------"
echo "✅ MISI SELESAI! State mendarat di cabang $CURRENT_BRANCH."
