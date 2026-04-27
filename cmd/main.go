package main

import (
	"os"
	"wallet-transfer-assignment/internal/db"
	"wallet-transfer-assignment/internal/handler"
	"wallet-transfer-assignment/internal/logger"
	"wallet-transfer-assignment/internal/middleware"
	"wallet-transfer-assignment/internal/models"
	"wallet-transfer-assignment/internal/process"
	"wallet-transfer-assignment/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	logger.Init()
	var configPath string
	defaultConfigPath := "configuration/pgConfig.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	} else {
		configPath = defaultConfigPath
	}

	cfg, err := db.LoadConfig(configPath)
	if err != nil {
		logger.Log.Error("Reading config file error:", err)
	}
	dbConn := db.NewPostgres(cfg)
	logger.Log.Info("Database connection established")

	// w := process.NewWalletPart(dbConn)
	// t := process.NewTransferPart(dbConn)
	// l := process.NewLedgerPart(dbConn)
	// i := process.NewIdemPart(dbConn)

	procs := &models.Processess{
		Wallet:     process.NewWalletPart(dbConn),
		Transfer:   process.NewTransferPart(dbConn),
		Ledger:     process.NewLedgerPart(dbConn),
		Idempotent: process.NewIdemPart(dbConn),
	}

	// svc := service.NewTransferService(dbConn, w, t, l, i)
	svc := service.NewTransferService(dbConn, procs)
	h := handler.NewHandler(svc)

	r := gin.Default()
	r.Use(middleware.LoggingMiddleware())
	r.POST("/transfers", h.CreateTransfer)

	r.Run(":8080")

}
