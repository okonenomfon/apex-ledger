package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/okonenomfon/apex-ledger/internal/db"
)

type transferRequest struct {
	FromAccountID int64 `json:"from_account_id" binding:"required,min=1"`
	ToAccountID   int64 `json:"to_account_id" binding:"required,min=1"`
	Amount        int64 `json:"amount" binding:"required,gt=0"` // > 0
}

func (server *Server) createTransfer(ctx *gin.Context) {
	var req transferRequest

	// Validate Input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Prepare Transaction
	arg := db.TransferParams{
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:        req.Amount,
	}

	// Execute ACID Transaction
	err := server.store.TransferTx(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// Success
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Transaction processed successfully",
		"amount":  req.Amount,
	})
}