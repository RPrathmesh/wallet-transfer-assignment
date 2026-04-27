package models

import (
	"wallet-transfer-assignment/internal/process"
)

type Processess struct {
	Wallet     *process.WalletPart
	Transfer   *process.TransferPart
	Ledger     *process.LedgerPart
	Idempotent *process.IdemPart
}
