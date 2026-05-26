package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http" // 🚩 PERBAIKAN 1: Tambahkan ini agar tidak 'undefined: http'
	"os"
	coretypes "github.com/aziskebanaran/bvm-core/x/bvm/types"
	"github.com/aziskebanaran/bvm-lib/crypto"
	"github.com/aziskebanaran/xbank/pkg/client"
	"github.com/spf13/cobra"
)

const walletFile = "wallet.json"

// 🚩 SATU PINTU: CLI hanya bicara ke xbankd (Gateway)
const gatewayURL = "http://localhost:9095"

func main() {
	var rootCmd = &cobra.Command{
		Use:   "xbank",
		Short: "XBank Production CLI Client",
	}

	rootCmd.AddCommand(bankCreateCmd())
	rootCmd.AddCommand(sendCmd())
	rootCmd.AddCommand(balanceCmd())
	rootCmd.AddCommand(historyCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// --- UNIT 1: CREATE (Melalui xbankd) ---
func bankCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create [username]",
		Short: "Membuat wallet melalui Central Node (xbankd)",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			username := args[0]
			fmt.Printf("🔐 Meminta XBank Central Node membuatkan identitas untuk @%s...\n", username)

			bvmClient := client.NewBVMClient(gatewayURL)

			endpoint := fmt.Sprintf("api/bank/create-wallet?username=%s", username)
			resp, err := bvmClient.GetSecureState(endpoint)
			if err != nil {
				fmt.Printf("❌ Gagal membuat wallet di Gateway: %v\n", err)
				return
			}

			walletData, _ := json.MarshalIndent(resp, "", "  ")
			err = ioutil.WriteFile(walletFile, walletData, 0600)
			if err != nil {
				fmt.Printf("❌ Gagal menyimpan kunci ke disk: %v\n", err)
				return
			}

			fmt.Printf("✅ Wallet Berhasil Dibuat!\n")
			fmt.Printf("👤 Address : %v\n", resp["address"])
			fmt.Printf("🔑 Mnemonic: %v\n", resp["mnemonic"])
			fmt.Println("⚠️  Simpan mnemonic ini dengan aman!")
		},
	}
}

func balanceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "balance",
		Short: "Cek saldo aset menggunakan standarisasi WalletState L1",
		Run: func(cmd *cobra.Command, args []string) {
			w, err := loadWallet()
			if err != nil { return }

			targetAddr := w.Address
			if w.EthAddress != "" { targetAddr = w.EthAddress }

			// Ketuk pintu Gateway xbankd
			url := fmt.Sprintf("%s/api/local/balance?address=%s", gatewayURL, targetAddr)
			respHttp, err := http.Get(url)
			if err != nil {
				fmt.Printf("❌ Gagal kontak Gateway XBankD: %v\n", err)
				return
			}
			defer respHttp.Body.Close()

			// 🚩 SEKARANG UNMARSHAL LANGSUNG KE STRUCT WALLETSTATE RESMI
			var ws coretypes.WalletState
			if err := json.NewDecoder(respHttp.Body).Decode(&ws); err != nil {
				fmt.Printf("❌ Gagal urai cetak biru WalletState: %v\n", err)
				return
			}

			fmt.Printf("\n💰 [REPORT SALDO XBANK LOKAL - SULTAN ENGINE]\n")
			fmt.Println("----------------------------------------------------------------------")
			fmt.Printf("Alamat Akun    : %s\n", ws.Address)
			if ws.Username != "" {
				fmt.Printf("Username       : @%s\n", ws.Username)
			}
			fmt.Printf("Saldo Display  : %s %s\n", ws.BalanceDisplay, ws.Symbol)
			fmt.Printf("Saldo Atomic   : %d Units\n", ws.BalanceAtomic)
			if ws.UTXOCount > 0 {
				fmt.Printf("Jumlah Keping  : %d UTXO\n", ws.UTXOCount)
			}
			fmt.Printf("Tipe Ledger    : %s\n", ws.Type)
			fmt.Printf("Status Wallet  : %s\n", ws.Status)
			fmt.Println("----------------------------------------------------------------------")
		},
	}
}

func sendCmd() *cobra.Command {
        var to string
        var amountFloat float64

        cmd := &cobra.Command{
                Use:   "send",
                Short: "Kirim aset via Jalur Murni UTXO terkalibrasi",
                Run: func(cmd *cobra.Command, args []string) {
                        w, _ := loadWallet()
                        bvmClient := client.NewBVMClient(gatewayURL)

                        // 1. Resolusi Identitas via Radar Nexus
                        finalRecipient := to
                        if len(to) < 4 || to[:4] != "bvmf" {
                                fmt.Printf("🔍 Menghubungi Radar Nexus untuk: %s...\n", to)
                                state, err := bvmClient.GetSecureState("api/search?username=" + to)
                                if err == nil && state["address"] != nil {
                                        finalRecipient = state["address"].(string)
                                        fmt.Printf("🎯 Target Terkunci: %s\n", finalRecipient)
                                }
                        }

                        // 2. Pengambilan Amunisi UTXO Lokal
                        utxos, err := bvmClient.GetUTXOList(w.EthAddress, "BVM")
                        if err != nil || len(utxos) == 0 {
                                fmt.Println("❌ Amunisi UTXO Kosong! Sektor penembakan dibatalkan.")
                                return
                        }

                        var inputIDs []string
                        for _, u := range utxos {
                                inputIDs = append(inputIDs, fmt.Sprintf("%s-%d", u.TxID, u.Index))
                        }

                        amountAtomic := uint64(amountFloat * 100000000)

                        // 🚀 KANAL INTERSEPSI FEE DINAMIS KERNEL JENDERAL:
                        var feeUTXO uint64 = 1000 // Fallback minimum aman

                        // Tarik info parameter gas price real-time dari jaringan melalui satelit node
                        info, err := bvmClient.GetNetworkInfo()
                        if err == nil && info.DynamicFee > 0 {
                                feeUTXO = info.DynamicFee
                        } else if err == nil && info.MinGasPrice > 0 {
                                feeUTXO = info.MinGasPrice // Cadangan jika DynamicFee kosong
                        }

                        // 3. 🚀 DELEGASI TUGAS: Panggil Mesin Perakit Kriptografi dengan Suntikan Gas Dinamis
                        reqBody, txID, err := bvmClient.SignAndPackUTXOMove(w, finalRecipient, amountAtomic, inputIDs, feeUTXO)
                        if err != nil {
                                fmt.Printf("❌ Gagal merakit amunisi transaksi: %v\n", err)
                                return
                        }

                        // 4. Tembak langsung ke pintu Gateway XBankD
                        err = bvmClient.BroadcastTX("/api/utxo/send", reqBody)
                        if err != nil {
                                fmt.Printf("❌ Ditolak Gateway/Core: %v\n", err)
                        } else {
                                fmt.Printf("🚀 SUKSES! TXID UTXO SULTAN: %s\n", txID)
                                fmt.Printf("⛽ GAS FEE DIPAKAI : %d Units Atomic\n", feeUTXO)
                                fmt.Println("💎 Amunisi kepingan UTXO sah berhasil menembus gerbang Router L1 Core!")
                        }
                },
        }

        cmd.Flags().StringVar(&to, "to", "", "Tujuan (@username/0x/bvmf)")
        cmd.Flags().Float64Var(&amountFloat, "amount", 0.0, "Jumlah BVM")
        return cmd
}


// --- UNIT 4: HISTORY (Melalui xbankd) ---
func historyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "history",
		Short: "Melihat riwayat kepingan (via Gateway)",
		Run: func(cmd *cobra.Command, args []string) {
			w, err := loadWallet()
			if err != nil { return }

			targetAddr := w.Address
			if w.EthAddress != "" { targetAddr = w.EthAddress }

			bvmClient := client.NewBVMClient(gatewayURL)
			utxos, err := bvmClient.GetUTXOList(targetAddr, "BVM")
			if err != nil {
				fmt.Printf("❌ Gateway gagal ambil history: %v\n", err)
				return
			}

			fmt.Printf("\n📜 [RIWAYAT UTXO: %s]\n", targetAddr)
			fmt.Println("----------------------------------------------------------------------")
			fmt.Printf("%-20s | %-15s | %-10s\n", "TXID-IDX", "AMOUNT", "STATUS")
			fmt.Println("----------------------------------------------------------------------")

			if len(utxos) == 0 {
				fmt.Println("         (Tidak ada kepingan ditemukan di alamat ini)         ")
			}

			for _, u := range utxos {
				idShort := fmt.Sprintf("%.10s-%d", u.TxID, u.Index)
				fmt.Printf("%-20s | %-15d | %s\n", idShort, u.Amount, u.Status)
			}
		},
	}
}

func loadWallet() (crypto.BVMWallet, error) {
	var w crypto.BVMWallet
	data, err := ioutil.ReadFile(walletFile)
	if err != nil {
		return w, err
	}
	err = json.Unmarshal(data, &w)
	return w, err
}
