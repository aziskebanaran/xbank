#!/bin/bash

# Target Operasi: XBank Sultan Engine
cd ~/xbank

echo "🏛️ Memulai sinkronisasi XBank Engine ke Awan..."

# 1. Pastikan database tidak ikut di-push (Bersihkan environment)
# Pastikan Anda memiliki .gitignore yang mengabaikan folder 'data/'
git add .

# 2. Ambil Versi Terakhir & Hitung Versi Baru (Semantik Versi)
latest_tag=$(git tag --list 'v*' | sort -V | tail -n 1)
if [ -z "$latest_tag" ]; then
    next_tag="v1.0.0"
else
    # Mengambil v1.0.x
    base_version=$(echo $latest_tag | cut -d. -f1,2)
    patch_version=$(echo $latest_tag | cut -d. -f3)
    next_tag="$base_version.$((patch_version + 1))"
fi

echo "📟 Versi Engine terakhir : $latest_tag"
echo "🆕 Menyiapkan versi baru  : $next_tag"

# 3. Pesan Komando
echo "📝 Apa pesan untuk versi $next_tag ini, Jenderal?"
read message

if [ -z "$message" ]; then
    message="XBank Engine Update: Stability & Sync Optimization"
fi

# 4. Eksekusi Git (Commit, Tag, Push)
git commit -m "$next_tag: $message"
git tag -a "$next_tag" -m "$message"

echo "📡 Mengirim armada XBank ke GitHub..."
git push origin HEAD
git push origin "$next_tag"

echo "---------------------------------------"
echo "✅ MISI XBANK SELESAI!"
echo "📍 Versi  : $next_tag"
echo "🚀 Status : Engine & Gateway aman di Awan."
