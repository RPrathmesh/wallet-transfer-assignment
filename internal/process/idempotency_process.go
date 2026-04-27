package process

import (
	"database/sql"
	"wallet-transfer-assignment/internal/logger"
)

type IdemRecord struct {
	Key      string
	Status   string
	Response []byte
}

type IdemPart struct {
	db *sql.DB
}

func NewIdemPart(db *sql.DB) *IdemPart {
	return &IdemPart{db: db}
}

// Try to insert
func (r *IdemPart) CreateIfNotExists(tx *sql.Tx, key string) (bool, error) {
	res, err := tx.Exec(`
	INSERT INTO idempotency_records (idempotency_key, status)
	VALUES ($1, 'IN_PROGRESS')
	ON CONFLICT DO NOTHING`, key)

	if err != nil {
		logger.Log.Error("Inserting record error:", err)
		return false, err
	}

	rows, _ := res.RowsAffected()
	return rows == 1, nil
}

func (r *IdemPart) Get(tx *sql.Tx, key string) (*IdemRecord, error) {
	row := tx.QueryRow(`
	SELECT idempotency_key, status, response
	FROM idempotency_records WHERE idempotency_key=$1`, key)

	var rec IdemRecord
	err := row.Scan(&rec.Key, &rec.Status, &rec.Response)
	if err != nil {

		logger.Log.Error("Getting data from db error:", err)
		return nil, err
	}
	return &rec, nil
}

func (r *IdemPart) MarkCompleted(tx *sql.Tx, key string, resp []byte) error {
	_, err := tx.Exec(`
	UPDATE idempotency_records 
	SET status='COMPLETED', response=$2
	WHERE idempotency_key=$1`, key, resp)
	return err
}

func (r *IdemPart) MarkFailed(tx *sql.Tx, key string) {
	tx.Exec(`
	UPDATE idempotency_records 
	SET status='FAILED'
	WHERE idempotency_key=$1`, key)
}
