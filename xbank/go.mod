module github.com/aziskebanaran/xbank

go 1.26.2

// 🚩 Paksa Go untuk mengambil bvm-lib dari folder lokal di Termux
replace github.com/aziskebanaran/bvm-lib => ../bvm-lib

require (
	github.com/aziskebanaran/bvm-core v1.1.28
	github.com/aziskebanaran/bvm-lib v1.0.3
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/cbergoon/merkletree v0.2.0 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/syndtr/goleveldb v1.0.1-0.20210819022825-2ae1ddf74ef7 // indirect
	github.com/tyler-smith/go-bip39 v1.1.0 // indirect
	github.com/vmihailenco/msgpack/v5 v5.4.1 // indirect
	github.com/vmihailenco/tagparser/v2 v2.0.0 // indirect
	golang.org/x/crypto v0.50.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/aziskebanaran/bvm-core => ../bvm-core
