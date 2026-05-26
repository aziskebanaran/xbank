package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
        "crypto/ecdsa"
        "crypto/rand"
        "crypto/x509"
        "encoding/hex"

        coretypes "github.com/aziskebanaran/bvm-core/x/bvm/types"
        "github.com/aziskebanaran/bvm-lib/crypto"
	"github.com/aziskebanaran/bvm-core/x/bvm/types"
	utxotypes "github.com/aziskebanaran/bvm-core/x/utxo/types"
)

type BVMClient struct {
	BaseURL string
	Client  *http.Client
}

func NewBVMClient(url string) *BVMClient {
	return &BVMClient{
		BaseURL: url,
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// Tipe data penampung respons dari API status/params L1 Core
type NetworkInfoResponse struct {
	DynamicFee  uint64 `json:"dynamic_fee"`
	MinGasPrice uint64 `json:"min_gas_price"`
	Height      int    `json:"height"`
	ChainID     uint64 `json:"chain_id"`
}

// GetNetworkInfo: Menghubungi gerbang satelit/core untuk mengambil regulasi gas price terbaru
func (c *BVMClient) GetNetworkInfo() (*NetworkInfoResponse, error) {
	// Tembak endpoint status L1 Core (melalui gateway xbankd yang mengarah ke port 8080/9095)
	resp, err := http.Get(fmt.Sprintf("%s/api/params", c.BaseURL))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("node merespon dengan status code: %d", resp.StatusCode)
	}

	var info NetworkInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	// Fallback guard jika di endpoint /api/status nilainya bernama min_gas_price
	if info.DynamicFee == 0 && info.MinGasPrice > 0 {
		info.DynamicFee = info.MinGasPrice
	} else if info.DynamicFee == 0 {
		info.DynamicFee = 1000 // Standar aman L1 Jenderal
	}

	return &info, nil
}

func (c *BVMClient) SignAndPackUTXOMove(
        w crypto.BVMWallet, 
        to string,
        amountAtomic uint64,
        inputIDs []string,
        feeAtomic uint64,   
        ) (map[string]interface{}, string, error) {

        var nonce uint64 = 0 
        currentTimestamp := time.Now().Unix()

        // 📡 MOBILISASI INTELLIGENCE: Ambil data ChainID secara real-time dari Core
        info, err := c.GetNetworkInfo()
        chainID := uint64(1989) // Fallback standar aman Jenderal
        if err == nil && info.ChainID > 0 {
                chainID = info.ChainID
        }

        // 1. Panggil Pemahat Resmi dari Core types Jenderal dengan Fee Dinamis
        tx := coretypes.NewUTXOMoveTransaction(
                w.EthAddress,
                to,
                amountAtomic,
                feeAtomic,
                "BVM",
                inputIDs,
                "Sent via XBank VIP UTXO",
                nonce,
                currentTimestamp,
		chainID,
        )

        // 2. Suntikkan Kunci Publik dompet Jenderal ke dalam objek transaksi
        tx.PublicKey = w.PublicKey

        // Update ID agar sinkron dengan data yang sudah lengkap
        tx.ID = tx.GenerateID()

        // 3. HITUNG HASH BAKU (Memanggil rumus CalculateHash() internal Core Jenderal)
        hashBytes, err := tx.CalculateHash()
        if err != nil {
                return nil, "", fmt.Errorf("gagal hitung hash: %v", err)
        }

        // 4. PROSES TANDA TANGAN MODERN (Memaksa ecdsa.SignASN1 agar lolos filter modern AuthKeeper)
        privBytes, err := hex.DecodeString(w.PrivateKey)
        if err != nil {
                return nil, "", fmt.Errorf("gagal decode private key: %v", err)
        }

        rawPriv, err := x509.ParseECPrivateKey(privBytes)
        if err != nil {
                return nil, "", fmt.Errorf("gagal parse private key ECDSA: %v", err)
        }

        // Cetak tanda tangan ASN1 (Hasilnya dijamin TIDAK 64 byte, sehingga masuk filter verifyECDSAModern)
        sig, err := ecdsa.SignASN1(rand.Reader, rawPriv, hashBytes)
        if err != nil {
                return nil, "", fmt.Errorf("gagal eksekusi SignASN1: %v", err)
        }
        tx.Signature = hex.EncodeToString(sig)

        // 5. PACKING payload biner utuh untuk dilempar ke jaringan HTTP
        reqBody := map[string]interface{}{
                "id":         tx.ID,
                "from":       tx.From,
                "to":         tx.To,
                "amount":     tx.Amount,
                "fee":        tx.Fee,
                "symbol":     tx.Symbol,
                "memo":       tx.Memo,
                "nonce":      tx.Nonce,
                "timestamp":  tx.Timestamp,
                "type":       tx.Type,
                "layer":      tx.Layer,
                "payload":    tx.Payload, 
                "public_key": tx.PublicKey,
                "signature":  tx.Signature,
		"chain_id":   tx.ChainID,
        }

        return reqBody, tx.ID, nil
}


// BroadcastTransaction: Mengirim objek Transaction resmi ke Gateway/Core
func (c *BVMClient) BroadcastTransaction(tx types.Transaction) error {
	url := fmt.Sprintf("%s/api/utxo/send", c.BaseURL)
	payload, _ := json.Marshal(tx)

	resp, err := c.Client.Post(url, "application/json", bytes.NewBuffer(payload))
	if err != nil { return err }
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Gagal siaran: HTTP %d", resp.StatusCode)
	}
	return nil
}

// GetSecureState: Jalur fleksibel untuk menarik state dari Core tanpa hardcoded path
func (c *BVMClient) GetSecureState(path string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/%s", c.BaseURL, path)
	resp, err := c.Client.Get(url)
	if err != nil { return nil, err }
	defer resp.Body.Close()

	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res, nil
}

// GetUTXOBalance: Mengambil total saldo kepingan dari Core
func (c *BVMClient) GetUTXOBalance(address, symbol string) (uint64, error) {
	url := fmt.Sprintf("%s/api/utxo/balance?address=%s&symbol=%s", c.BaseURL, address, symbol)

	resp, err := c.Client.Get(url)
	if err != nil { return 0, err }
	defer resp.Body.Close()

	var res struct {
		Balance uint64 `json:"balance"`
		Status  string `json:"status"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return 0, err
	}

	return res.Balance, nil
}

// BroadcastUTXO: Mengirim transaksi kepingan aset yang sudah ditandatangani ke Mempool Core
func (c *BVMClient) BroadcastUTXO(tx interface{}) error {
	url := fmt.Sprintf("%s/api/utxo/send", c.BaseURL)

	payload, _ := json.Marshal(tx)
	resp, err := c.Client.Post(url, "application/json", bytes.NewBuffer(payload))
	if err != nil { return err }
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Gagal siaran: %s", string(body))
	}

	return nil
}

// GetUTXOList: Mengambil daftar kepingan mentah dari Core L1
func (c *BVMClient) GetUTXOList(address, symbol string) ([]utxotypes.UTXO, error) {
	url := fmt.Sprintf("%s/api/utxo/list?address=%s&symbol=%s", c.BaseURL, address, symbol)

	resp, err := c.Client.Get(url)
	if err != nil { return nil, err }
	defer resp.Body.Close()

	var res struct {
		UTXOs  []utxotypes.UTXO `json:"utxos"`
		Status string           `json:"status"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("Gagal parsing JSON Core: %v", err)
	}

	return res.UTXOs, nil
}

// BroadcastTX: Jalur VIP yang Fleksibel untuk amunisi transaksi generic
func (c *BVMClient) BroadcastTX(path string, data interface{}) error {
	url := fmt.Sprintf("%s%s", c.BaseURL, path)

	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("gagal packing amunisi: %v", err)
	}

	resp, err := c.Client.Post(url, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("🛰️ Jalur Komunikasi Terputus: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

