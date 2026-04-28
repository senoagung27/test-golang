package handlers

import (
	"errors"

	"soal-test-tahap-2-rest-api-golang/internal/middleware"
	"soal-test-tahap-2-rest-api-golang/internal/models"
	"soal-test-tahap-2-rest-api-golang/internal/queue"
	"soal-test-tahap-2-rest-api-golang/internal/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errInsufficient = errors.New("insufficient balance")

type topUpReq struct {
	Amount int64 `json:"amount"`
}

type topUpResult struct {
	TopUpID       string `json:"top_up_id"`
	AmountTopUp   int64  `json:"amount_top_up"`
	BalanceBefore int64  `json:"balance_before"`
	BalanceAfter  int64  `json:"balance_after"`
	CreatedDate   string `json:"created_date"`
}

func (h *Handler) TopUp(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req topUpReq
	if err := c.BodyParser(&req); err != nil || req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}

	var out topUpResult
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", uid).Error; err != nil {
			return err
		}
		before := u.Balance
		u.Balance += req.Amount
		if err := tx.Save(&u).Error; err != nil {
			return err
		}
		tu := models.TopUp{UserID: uid, Amount: req.Amount}
		if err := tx.Create(&tu).Error; err != nil {
			return err
		}
		tid := tu.ID
		ledger := models.Transaction{
			UserID:          uid,
			Status:          "SUCCESS",
			TransactionType: "CREDIT",
			Amount:          req.Amount,
			Remarks:         "",
			BalanceBefore:   before,
			BalanceAfter:    u.Balance,
			TopUpID:         &tid,
		}
		if err := tx.Create(&ledger).Error; err != nil {
			return err
		}
		out = topUpResult{
			TopUpID:       tu.ID.String(),
			AmountTopUp:   req.Amount,
			BalanceBefore: before,
			BalanceAfter:  u.Balance,
			CreatedDate:   response.DocTime(tu.CreatedAt),
		}
		return nil
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}
	return c.JSON(response.Success(out))
}

type payReq struct {
	Amount  int64  `json:"amount"`
	Remarks string `json:"remarks"`
}

type payResult struct {
	PaymentID     string `json:"payment_id"`
	Amount        int64  `json:"amount"`
	Remarks       string `json:"remarks"`
	BalanceBefore int64  `json:"balance_before"`
	BalanceAfter  int64  `json:"balance_after"`
	CreatedDate   string `json:"created_date"`
}

func (h *Handler) Pay(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req payReq
	if err := c.BodyParser(&req); err != nil || req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}

	var out payResult
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", uid).Error; err != nil {
			return err
		}
		if u.Balance < req.Amount {
			return errInsufficient
		}
		before := u.Balance
		u.Balance -= req.Amount
		if err := tx.Save(&u).Error; err != nil {
			return err
		}
		p := models.Payment{UserID: uid, Amount: req.Amount, Remarks: req.Remarks}
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		pid := p.ID
		ledger := models.Transaction{
			UserID:          uid,
			Status:          "SUCCESS",
			TransactionType: "DEBIT",
			Amount:          req.Amount,
			Remarks:         req.Remarks,
			BalanceBefore:   before,
			BalanceAfter:    u.Balance,
			PaymentID:       &pid,
		}
		if err := tx.Create(&ledger).Error; err != nil {
			return err
		}
		out = payResult{
			PaymentID:     p.ID.String(),
			Amount:        req.Amount,
			Remarks:       req.Remarks,
			BalanceBefore: before,
			BalanceAfter:  u.Balance,
			CreatedDate:   response.DocTime(p.CreatedAt),
		}
		return nil
	})
	if errors.Is(err, errInsufficient) {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Balance is not enough"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}
	return c.JSON(response.Success(out))
}

type transferReq struct {
	TargetUser uuid.UUID `json:"target_user"`
	Amount     int64     `json:"amount"`
	Remarks    string    `json:"remarks"`
}

type transferResult struct {
	TransferID    string `json:"transfer_id"`
	Amount        int64  `json:"amount"`
	Remarks       string `json:"remarks"`
	BalanceBefore int64  `json:"balance_before"`
	BalanceAfter  int64  `json:"balance_after"`
	CreatedDate   string `json:"created_date"`
}

// Transfer debits sender immediately and enqueues credit for recipient (background worker).
func (h *Handler) Transfer(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req transferReq
	if err := c.BodyParser(&req); err != nil || req.Amount <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}
	if req.TargetUser == uid {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Cannot transfer to the same account"})
	}

	if h.RDB == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Transfer queue unavailable"})
	}

	var out transferResult
	var trID uuid.UUID
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var target models.User
		if err := tx.First(&target, "id = ?", req.TargetUser).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return gorm.ErrRecordNotFound
			}
			return err
		}
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", uid).Error; err != nil {
			return err
		}
		if u.Balance < req.Amount {
			return errInsufficient
		}
		before := u.Balance
		u.Balance -= req.Amount
		if err := tx.Save(&u).Error; err != nil {
			return err
		}
		tr := models.Transfer{
			FromUserID: uid,
			ToUserID:   req.TargetUser,
			Amount:     req.Amount,
			Remarks:    req.Remarks,
			Status:     "PENDING",
		}
		if err := tx.Create(&tr).Error; err != nil {
			return err
		}
		trID = tr.ID
		ledger := models.Transaction{
			UserID:          uid,
			Status:          "SUCCESS",
			TransactionType: "DEBIT",
			Amount:          req.Amount,
			Remarks:         req.Remarks,
			BalanceBefore:   before,
			BalanceAfter:    u.Balance,
			TransferID:      &trID,
		}
		if err := tx.Create(&ledger).Error; err != nil {
			return err
		}
		out = transferResult{
			TransferID:    tr.ID.String(),
			Amount:        req.Amount,
			Remarks:       req.Remarks,
			BalanceBefore: before,
			BalanceAfter:  u.Balance,
			CreatedDate:   response.DocTime(tr.CreatedAt),
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Target user not found"})
	}
	if errors.Is(err, errInsufficient) {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Balance is not enough"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	if err := queue.EnqueueTransfer(c.Context(), h.RDB, h.CFG.TransferQueueKey, queue.TransferJob{TransferID: trID.String()}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Failed to enqueue transfer"})
	}

	return c.JSON(response.Success(out))
}
