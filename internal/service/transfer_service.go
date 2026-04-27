package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"wallet-transfer-assignment/internal/logger"
	"wallet-transfer-assignment/internal/models"

	"github.com/google/uuid"
)

type TransferService struct {
	db *sql.DB
	// walletPart   *process.WalletPart
	// transferPart *process.TransferPart
	// ledgerPart   *process.LedgerPart
	// idemPart     *process.IdemPart
	procs *models.Processess
}

func NewTransferService(db *sql.DB,
	// w *process.WalletPart,
	// t *process.TransferPart,
	// l *process.LedgerPart,
	// i *process.IdemPart) *TransferService {
	procs *models.Processess) *TransferService {
	// return &TransferService{db, w, t, l, i}
	return &TransferService{db, procs}
}

func (s *TransferService) CreateTransfer(ctx context.Context, req models.TransferRequest) (*models.TransferResponse, error) {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Idempotency lock
	created, err := s.procs.Idempotent.CreateIfNotExists(tx, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}

	if !created {
		rec, err := s.procs.Idempotent.Get(tx, req.IdempotencyKey)
		if err != nil {
			return nil, err
		}

		if rec.Status == "COMPLETED" {
			var resp models.TransferResponse
			json.Unmarshal(rec.Response, &resp)
			return &resp, nil
		}

		return nil, fmt.Errorf("request already in progress")
	}

	// sync Lock wallets
	from, err := s.procs.Wallet.GetForUpdate(tx, req.FromWalletId)
	if err != nil {
		s.procs.Idempotent.MarkFailed(tx, req.IdempotencyKey)
		logger.Log.Error("Error getting from data ")
		return nil, err
	}

	to, err := s.procs.Wallet.GetForUpdate(tx, req.ToWalletId)
	if err != nil {
		s.procs.Idempotent.MarkFailed(tx, req.IdempotencyKey)
		logger.Log.Error("Error getting to data ")
		return nil, err
	}

	if from.Balance < req.Amount {
		s.procs.Idempotent.MarkFailed(tx, req.IdempotencyKey)
		logger.Log.Warn("insufficient funds")
		return nil, fmt.Errorf("insufficient funds")
	}

	from.Balance -= req.Amount
	to.Balance += req.Amount

	if err := s.procs.Wallet.Update(tx, from); err != nil {

		logger.Log.Error("Error updating from data ")
		return nil, err
	}
	if err := s.procs.Wallet.Update(tx, to); err != nil {
		logger.Log.Error("Error updating from data ")
		return nil, err
	}

	tid := uuid.New().String()

	err = s.procs.Transfer.Create(tx, tid, req.FromWalletId, req.ToWalletId, req.Amount, "PROCESSED")
	if err != nil {
		logger.Log.Error("Error Transfer from- to data ")
		return nil, err
	}

	s.procs.Ledger.Create(tx, req.FromWalletId, tid, "DEBIT", req.Amount)
	s.procs.Ledger.Create(tx, req.ToWalletId, tid, "CREDIT", req.Amount)

	resp := models.TransferResponse{
		TransferId: tid,
		Status:     "PROCESSED",
	}

	respBytes, _ := json.Marshal(resp)

	//  critical alert: same transaction
	if err := s.procs.Idempotent.MarkCompleted(tx, req.IdempotencyKey, respBytes); err != nil {

		logger.Log.Error("Error marking data ")
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		logger.Log.Error("Error commiting data ")
		return nil, err
	}

	return &resp, nil
}
