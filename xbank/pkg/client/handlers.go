package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/aziskebanaran/bvm-lib/crypto"
	coretypes "github.com/aziskebanaran/bvm-core/x/bvm/types"
	"github.com/aziskebanaran/bvm-lib/storage"
)


// HandleCreateWallet: Handler Sultan Murni Offline - Kebal Blokade Core L1!
func HandleCreateWallet(bvmClient *BVMClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Kita tidak butuh interogasi username ke Core L1 lagi untuk mencetak kunci privat!
		// 1. Lahirkan 12 Kata Mnemonic Rahasia secara Offline
		mnemonic, err := crypto.GenerateMnemonic()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "❌ Gagal generate mnemonic"})
			return
		}

		// 2. Turunkan 3 Dimensi Alamat Sekaligus (bvmf, 0x, nexus_) secara Kriptografis Deteministik
		wallet, err := crypto.CreateFromMnemonic(mnemonic, 0)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		// 🚩 CATATAN: Pendaftaran On-Chain kita amputasi dari sini agar user bisa membuat dompet kapan saja 
		// walau Core L1 sedang sibuk memahat blok!

		// 3. Kembalikan data dompet hybrid super lengkap ke CLI Jenderal
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(wallet)
	}
}

// HandleLocalBalance: Memetakan respons murni Core L1 ke format WalletState resmi
func HandleLocalBalance(db storage.BVMStore, bvmClient *BVMClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		// 1. Tembak endpoint /api/utxo/balance murni L1 Core
		urlPath := fmt.Sprintf("api/utxo/balance?address=%s&symbol=BVM", addr)
		rawMap, err := bvmClient.GetSecureState(urlPath)
		var ws coretypes.WalletState
		if err != nil || rawMap == nil {
			ws = coretypes.WalletState{
				Address:        addr,
				BalanceDisplay: "0.00000000",
				Symbol:         "BVM",
				Type:           "NONE",
				Status:         "OFFLINE",
			}
		} else {
			// 2. 🚩 JALUR ADAPTIF SULTAN: Ambil nilai "balance" mentah dari Core
			var atomicBal uint64
			if balRaw, ok := rawMap["balance"]; ok {
				// Convert dari float64 bawaan JSON generic ke uint64
				if balFloat, ok := balRaw.(float64); ok {
					atomicBal = uint64(balFloat)
				}
			}

			// 3. Rakit WalletState resmi dengan pembagian presisi (dibagi 10^8)
			displayBal := fmt.Sprintf("%.8f", float64(atomicBal)/100000000.0)

			// Ambil simbol atau fallback ke BVM
			symbol, _ := rawMap["symbol"].(string)
			if symbol == "" { symbol = "BVM" }

			ws = coretypes.WalletState{
				Address:        addr,
				BalanceAtomic:  atomicBal,      // ✅ SEKARANG SUDAH TERISI NYATA!
				BalanceDisplay: displayBal,     // ✅ SEKARANG SUDAH TERISI NYATA!
				Symbol:         symbol,
				Nonce:          0,
				Status:         "active",
				Type:           "UTXO_BASED",
			}
		}

		// 4. Pahat hasil sinkronisasi WalletState yang valid ke LevelDB lokal xbankd
		stateBytes, _ := json.Marshal(ws)
		db.Put("balance:"+addr, string(stateBytes))

		w.Header().Set("Content-Type", "application/json")
		w.Write(stateBytes)
	}
}


// HandleLocalBlock: Mengambil data blok yang sudah disinkronisasi dari DB Lokal
func HandleLocalBlock(db storage.BVMStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h := r.URL.Query().Get("height")
		var blockJSON string
		err := db.Get("block:"+h, &blockJSON)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"error":"Blok belum disedot dari Core"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, blockJSON)
	}
}

// HandleSend: Menembakkan transaksi langsung ke mempool UTXO Core L1
func HandleSend(bvmClient *BVMClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var tx interface{}
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			http.Error(w, "Paket Rusak", 400)
			return
		}
		err := bvmClient.BroadcastTX("/api/utxo/send", tx)
		if err != nil {
			w.WriteHeader(500)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
}

// HandleUTXOList: Forwarder riwayat kepingan (History) langsung murni dari Core L1
func HandleUTXOList(coreURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		sym := r.URL.Query().Get("symbol")

		resp, err := http.Get(fmt.Sprintf("%s/api/utxo/list?address=%s&symbol=%s", coreURL, addr, sym))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error":"Core L1 tidak merespon"}`)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		io.Copy(w, resp.Body)
	}
}

// Tambahkan metode ini di struct BVMClient Jenderal jika belum ada
func (c *BVMClient) RegisterOnChain(username, address string) error {
        // Arahkan tembakan ke HandleRegisterUser / HandleSearchUser register di Port 8080 Core Jenderal
        resp, err := http.Post(
                fmt.Sprintf("%s/api/app/register?username=%s&address=%s", c.BaseURL, username, address),
                "application/json",
                nil,
        )
        if err != nil {
                return err
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
                var errResp map[string]string
                json.NewDecoder(resp.Body).Decode(&errResp)
                if errResp["error"] != "" {
                        return fmt.Errorf(errResp["error"])
                }
                return fmt.Errorf("ditolak oleh Core L1 dengan status: %d", resp.StatusCode)
        }
        return nil
}
