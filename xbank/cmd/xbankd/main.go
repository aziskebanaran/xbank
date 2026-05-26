package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/aziskebanaran/bvm-lib/storage"
	"github.com/aziskebanaran/xbank/pkg/client"
)

func main() {
	coreURL := "http://localhost:8080"
	gatewayPort := ":9095"

	fmt.Println("🏛️ XBank Node: FULL BLOCK SYNCHRONIZER (Direct L1 Pumper)")

	db, err := storage.NewLevelDBStore("./data/blockchain_db", 8)
	if err != nil {
		log.Fatalf("❌ Gagal akses database lokal: %v", err)
	}
	defer db.Close()

	bvmClient := client.NewBVMClient(coreURL)

	// --- 🚀 WORKER PENYEDOT BLOK (FULL SYNC) ---
	go func() {
		for {
			localHeight := getXBankLocalHeight(db)

			remoteHeight, err := fetchRemoteHeight(coreURL)
			if err != nil {
				fmt.Printf("⚠️ Core sedang sibuk memahat, menunggu sinyal... Erf: %v\n", err)
				time.Sleep(5 * time.Second)
				continue
			}

			if localHeight < remoteHeight {
				fmt.Printf("📥 Sinkronisasi Dipacu: Lokal [#%d] <-> Core [#%d]\n", localHeight, remoteHeight)
				for h := localHeight + 1; h <= remoteHeight; h++ {
					blockData, err := fetchRawBlockFromCore(coreURL, h)
					if err != nil {
						fmt.Printf("❌ Gagal merampok data Blok #%d dari Core: %v\n", h, err)
						break
					}

					blockJSON, _ := json.Marshal(blockData)
					db.Put(fmt.Sprintf("block:%d", h), string(blockJSON))
					db.Put("last_height", strconv.Itoa(h))
					db.Put("m:height", strconv.Itoa(h))
					fmt.Printf("🧱 [SYNC] Blok #%d berhasil dipahat ke Disk Lokal!\n", h)
				}
			} else {
				fmt.Printf("😴 Gudang Data Sinkron di Height #%d. Memantau siklus pemahatan...\n", localHeight)
			}

			time.Sleep(60 * time.Second)
		}
	}()

	// --- 📡 SEKARANG MURNI DIPANGGIL DARI PACKAGE CLIENT YANG SATU ATAP ---
	http.HandleFunc("/api/local/balance", client.HandleLocalBalance(db, bvmClient))
	http.HandleFunc("/api/local/block", client.HandleLocalBlock(db))
        http.HandleFunc("/api/utxo/send", client.HandleSend(bvmClient))
	http.HandleFunc("/api/utxo/list", client.HandleUTXOList(coreURL))
	http.HandleFunc("/api/bank/create-wallet", client.HandleCreateWallet(bvmClient))

	fmt.Printf("📢 XBank Satelit Node aktif di port %s\n", gatewayPort)

	log.Fatal(http.ListenAndServe(gatewayPort, nil))
}

func getXBankLocalHeight(db storage.BVMStore) int {
	var heightStr string
	err := db.Get("last_height", &heightStr)
	if err == nil {
		h, _ := strconv.Atoi(heightStr)
		if h > 0 { return h }
	}
	err = db.Get("m:height", &heightStr)
	if err == nil {
		h, _ := strconv.Atoi(heightStr)
		return h
	}
	return 0
}

func fetchRemoteHeight(baseURL string) (int, error) {
	resp, err := http.Get(baseURL + "/api/status")
	if err != nil { return 0, err }
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	if h, ok := result["height"]; ok && h != nil {
		switch v := h.(type) {
		case float64: return int(v), nil
		case int:     return v, nil
		case string:  heightInt, _ := strconv.Atoi(v); return heightInt, nil
		}
	}
	return 0, fmt.Errorf("kunci 'height' tidak terdeteksi")
}

func fetchRawBlockFromCore(baseURL string, height int) (map[string]interface{}, error) {
	resp, err := http.Get(fmt.Sprintf("%s/api/block/%d", baseURL, height))
	if err != nil { return nil, err }
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("core merespon dengan status code: %d", resp.StatusCode)
	}

	var block map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&block); err != nil { return nil, err }

	return block, nil
}
