package process

import "database/sql"

type TransferPart struct {
	db *sql.DB
}

func NewTransferPart(db *sql.DB) *TransferPart {
	return &TransferPart{db: db}
}

func (r *TransferPart) Create(tx *sql.Tx, id, from, to string, amount int64, status string) error {
	_, err := tx.Exec(`
	INSERT INTO transfers(id, from_wallet, to_wallet, amount, status)
	VALUES($1,$2,$3,$4,$5)`, id, from, to, amount, status)
	return err
}
