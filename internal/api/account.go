package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type createAccountRequest struct {
	Owner    string `json:"owner" binding:"required"`
	Currency string `json:"currency" binding:"required,oneof=USD EUR NGN"`
	Balance  int64  `json:"balance" binding:"required,min=0"` // Initial balance in cents
}

func (server *Server) createAccount(ctx *gin.Context) {
	var req createAccountRequest
	
	// Validate Input
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// Execute Business Logic
	id, err := server.store.CreateAccount(ctx, req.Owner, req.Currency, req.Balance)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// Return Response
	ctx.JSON(http.StatusOK, gin.H{
		"id":       id,
		"owner":    req.Owner,
		"currency": req.Currency,
		"balance":  req.Balance,
	})
}