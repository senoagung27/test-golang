package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TopUp struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"top_up_id"`
	UserID    uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	Amount    int64     `json:"amount"`
	CreatedAt time.Time `json:"created_date"`
}

func (t *TopUp) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type Payment struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"payment_id"`
	UserID    uuid.UUID `gorm:"type:uuid;index"`
	Amount    int64     `json:"amount"`
	Remarks   string    `json:"remarks"`
	CreatedAt time.Time `json:"created_date"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type Transfer struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"transfer_id"`
	FromUserID uuid.UUID `gorm:"type:uuid;index"`
	ToUserID   uuid.UUID `gorm:"type:uuid;index"`
	Amount     int64     `json:"amount"`
	Remarks    string    `json:"remarks"`
	Status     string    `gorm:"index;default:PENDING" json:"status"` // PENDING | COMPLETED
	CreatedAt  time.Time `json:"created_date"`
	UpdatedAt  time.Time
}

func (t *Transfer) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.Status == "" {
		t.Status = "PENDING"
	}
	return nil
}

type Transaction struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey" json:"-"`
	UserID           uuid.UUID  `gorm:"type:uuid;index" json:"user_id"`
	Status           string     `json:"status"`
	TransactionType  string     `gorm:"column:transaction_type" json:"transaction_type"` // CREDIT | DEBIT
	Amount           int64      `json:"amount"`
	Remarks          string     `json:"remarks"`
	BalanceBefore    int64      `json:"balance_before"`
	BalanceAfter     int64      `json:"balance_after"`
	TopUpID          *uuid.UUID `gorm:"type:uuid" json:"-"`
	PaymentID        *uuid.UUID `gorm:"type:uuid" json:"-"`
	TransferID       *uuid.UUID `gorm:"type:uuid" json:"-"`
	CreatedAt        time.Time  `json:"created_date"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}
