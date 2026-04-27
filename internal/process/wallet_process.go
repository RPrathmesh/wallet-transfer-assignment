package process

import "database/sql"

type Wallet struct {
	ID      string
	Balance int64
}

type WalletPart struct {
	db *sql.DB
}

func NewWalletPart(db *sql.DB) *WalletPart {
	return &WalletPart{db: db}
}

func (r *WalletPart) GetForUpdate(tx *sql.Tx, id string) (*Wallet, error) {
	row := tx.QueryRow("SELECT id, balance FROM wallets WHERE id=$1 FOR UPDATE", id)

	var w Wallet
	err := row.Scan(&w.ID, &w.Balance)
	return &w, err
}

func (r *WalletPart) Update(tx *sql.Tx, w *Wallet) error {
	_, err := tx.Exec("UPDATE wallets SET balance=$1 WHERE id=$2", w.Balance, w.ID)
	return err
}
