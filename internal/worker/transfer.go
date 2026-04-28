package worker

import (
	"context"
	"errors"
	"fmt"
	"log"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	"soal-test-tahap-2-rest-api-golang/internal/models"
	"soal-test-tahap-2-rest-api-golang/internal/queue"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RunTransferWorker processes credit side of transfers from Redis queue.
func RunTransferWorker(ctx context.Context, db *gorm.DB, rdb *redis.Client, cfg config.Config) error {
	if rdb == nil {
		return errors.New("redis client is nil")
	}
	log.Printf("transfer worker listening on queue %s", cfg.TransferQueueKey)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		job, err := queue.BlockingPopTransfer(ctx, rdb, cfg.TransferQueueKey)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("queue pop error: %v", err)
			continue
		}
		if job == nil {
			continue
		}
		if err := processTransferJob(ctx, db, job.TransferID); err != nil {
			log.Printf("transfer job %s failed: %v", job.TransferID, err)
		}
	}
}

func processTransferJob(ctx context.Context, db *gorm.DB, transferIDStr string) error {
	id, err := uuid.Parse(transferIDStr)
	if err != nil {
		return fmt.Errorf("parse transfer id: %w", err)
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tr models.Transfer
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&tr, "id = ?", id).Error; err != nil {
			return err
		}
		if tr.Status != "PENDING" {
			return nil
		}

		var recv models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&recv, "id = ?", tr.ToUserID).Error; err != nil {
			return err
		}
		before := recv.Balance
		recv.Balance += tr.Amount
		if err := tx.Save(&recv).Error; err != nil {
			return err
		}

		ledger := models.Transaction{
			UserID:          tr.ToUserID,
			Status:          "SUCCESS",
			TransactionType: "CREDIT",
			Amount:          tr.Amount,
			Remarks:         tr.Remarks,
			BalanceBefore:   before,
			BalanceAfter:    recv.Balance,
			TransferID:      &tr.ID,
		}
		if err := tx.Create(&ledger).Error; err != nil {
			return err
		}

		tr.Status = "COMPLETED"
		return tx.Save(&tr).Error
	})
}
