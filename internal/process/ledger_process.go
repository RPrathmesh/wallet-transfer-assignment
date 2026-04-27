package process

import "database/sql"

type LedgerPart struct {
	db *sql.DB
}

func NewLedgerPart(db *sql.DB) *LedgerPart {
	return &LedgerPart{db: db}
}

func (r *LedgerPart) Create(tx *sql.Tx, walletID, transferID, typ string, amount int64) error {
	_, err := tx.Exec(`
	INSERT INTO ledger_entries(wallet_id, transfer_id, type, amount)
	VALUES($1,$2,$3,$4)`, walletID, transferID, typ, amount)
	return err
}
