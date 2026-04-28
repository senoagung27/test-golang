package handlers

import (
	"soal-test-tahap-2-rest-api-golang/internal/middleware"
	"soal-test-tahap-2-rest-api-golang/internal/models"
	"soal-test-tahap-2-rest-api-golang/internal/response"

	"github.com/gofiber/fiber/v2"
)

type transactionItem struct {
	TransferID       *string `json:"transfer_id,omitempty"`
	PaymentID        *string `json:"payment_id,omitempty"`
	TopUpID          *string `json:"top_up_id,omitempty"`
	Status           string  `json:"status"`
	UserID           string  `json:"user_id"`
	TransactionType  string  `json:"transaction_type"`
	Amount           int64   `json:"amount"`
	Remarks          string  `json:"remarks"`
	BalanceBefore    int64   `json:"balance_before"`
	BalanceAfter     int64   `json:"balance_after"`
	CreatedDate      string  `json:"created_date"`
}

func (h *Handler) Transactions(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var rows []models.Transaction
	if err := h.DB.Where("user_id = ?", uid).Order("created_at DESC").Find(&rows).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	out := make([]transactionItem, 0, len(rows))
	for _, r := range rows {
		item := transactionItem{
			Status:          r.Status,
			UserID:          r.UserID.String(),
			TransactionType: r.TransactionType,
			Amount:          r.Amount,
			Remarks:         r.Remarks,
			BalanceBefore:   r.BalanceBefore,
			BalanceAfter:    r.BalanceAfter,
			CreatedDate:     response.DocTime(r.CreatedAt),
		}
		if r.TransferID != nil {
			s := r.TransferID.String()
			item.TransferID = &s
		}
		if r.PaymentID != nil {
			s := r.PaymentID.String()
			item.PaymentID = &s
		}
		if r.TopUpID != nil {
			s := r.TopUpID.String()
			item.TopUpID = &s
		}
		out = append(out, item)
	}

	return c.JSON(response.Success(out))
}
