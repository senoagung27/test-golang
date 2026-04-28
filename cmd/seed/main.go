package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	"soal-test-tahap-2-rest-api-golang/internal/database"
	"soal-test-tahap-2-rest-api-golang/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const n = 100

func main() {
	wipe := flag.Bool("wipe", false, "truncate users dan tabel terkait lalu isi ulang")
	flag.Parse()

	cfg := config.Load()
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	if *wipe {
		if err := truncateAll(db); err != nil {
			log.Fatalf("truncate: %v", err)
		}
		log.Println("tables truncated")
	} else {
		var existing int64
		if err := db.Model(&models.User{}).Count(&existing).Error; err != nil {
			log.Fatal(err)
		}
		if existing > 0 {
			log.Fatal("database sudah berisi users: jalankan lagi dengan -wipe untuk mengosongkan tabel terlebih dahulu")
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	pinHash := string(hash)

	base := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	users := make([]models.User, n)

	for i := 0; i < n; i++ {
		t := base.Add(time.Duration(i) * time.Minute)
		users[i] = models.User{
			FirstName:   fmt.Sprintf("Dummy%d", i+1),
			LastName:    "User",
			PhoneNumber: fmt.Sprintf("08%010d", i),
			Address:     fmt.Sprintf("Jl. Seed No.%d", i+1),
			PINHash:     pinHash,
			Balance:     0,
		}
		users[i].ID = uuid.Nil
		users[i].CreatedAt = t
		users[i].UpdatedAt = t
		if err := db.Create(&users[i]).Error; err != nil {
			log.Fatalf("create user %d: %v", i, err)
		}
	}

	topUps := make([]models.TopUp, n)
	for i := 0; i < n; i++ {
		t := base.Add(time.Duration(i) * time.Minute).Add(1 * time.Second)
		topUps[i] = models.TopUp{
			UserID: users[i].ID,
			Amount: int64(50_000 + i*1_000),
		}
		topUps[i].CreatedAt = t
		if err := db.Create(&topUps[i]).Error; err != nil {
			log.Fatalf("create top_up %d: %v", i, err)
		}
	}

	payments := make([]models.Payment, n)
	for i := 0; i < n; i++ {
		t := base.Add(time.Duration(i) * time.Minute).Add(2 * time.Second)
		payments[i] = models.Payment{
			UserID:  users[i].ID,
			Amount:  int64(5_000 + i*100),
			Remarks: fmt.Sprintf("seed payment #%d", i+1),
		}
		payments[i].CreatedAt = t
		if err := db.Create(&payments[i]).Error; err != nil {
			log.Fatalf("create payment %d: %v", i, err)
		}
	}

	transfers := make([]models.Transfer, n)
	for i := 0; i < n; i++ {
		to := (i + 1) % n
		t := base.Add(time.Duration(i) * time.Minute).Add(3 * time.Second)
		st := "COMPLETED"
		if i%5 == 0 {
			st = "PENDING"
		}
		transfers[i] = models.Transfer{
			FromUserID: users[i].ID,
			ToUserID:   users[to].ID,
			Amount:     int64(10_000 + i*200),
			Remarks:    fmt.Sprintf("seed transfer #%d", i+1),
			Status:     st,
		}
		transfers[i].CreatedAt = t
		transfers[i].UpdatedAt = t
		if err := db.Create(&transfers[i]).Error; err != nil {
			log.Fatalf("create transfer %d: %v", i, err)
		}
	}

	// Satu baris ledger per kombinasi (top_up | payment | transfer) agar 100 transaksi dan referensi terisi.
	for i := 0; i < n; i++ {
		t := base.Add(time.Duration(i)*time.Minute + 4*time.Second)
		var tx models.Transaction
		switch i % 3 {
		case 0:
			tu := topUps[i]
			amt := tu.Amount
			before := int64(i * 10_000)
			after := before + amt
			tid := tu.ID
			tx = models.Transaction{
				UserID:          users[i].ID,
				Status:          "SUCCESS",
				TransactionType: "CREDIT",
				Amount:          amt,
				Remarks:         "seed top-up",
				BalanceBefore:   before,
				BalanceAfter:    after,
				TopUpID:         &tid,
				CreatedAt:       t,
			}
		case 1:
			p := payments[i]
			amt := p.Amount
			before := int64(500_000 + i*5_000)
			after := before - amt
			pid := p.ID
			tx = models.Transaction{
				UserID:          users[i].ID,
				Status:          "SUCCESS",
				TransactionType: "DEBIT",
				Amount:          amt,
				Remarks:         p.Remarks,
				BalanceBefore:   before,
				BalanceAfter:    after,
				PaymentID:       &pid,
				CreatedAt:       t,
			}
		default:
			tr := transfers[i]
			amt := tr.Amount
			before := int64(800_000 + i*3_000)
			after := before - amt
			trid := tr.ID
			tx = models.Transaction{
				UserID:          users[i].ID,
				Status:          "SUCCESS",
				TransactionType: "DEBIT",
				Amount:          amt,
				Remarks:         tr.Remarks,
				BalanceBefore:   before,
				BalanceAfter:    after,
				TransferID:      &trid,
				CreatedAt:       t,
			}
		}
		if err := db.Create(&tx).Error; err != nil {
			log.Fatalf("create transaction %d: %v", i, err)
		}
	}

	// Saldo user diset konsisten kasar untuk pengujian (ledger dummy tidak dijumlahkan otomatis).
	for i := 0; i < n; i++ {
		if err := db.Model(&users[i]).Update("balance", int64(1_000_000+i*1234)).Error; err != nil {
			log.Fatalf("update balance %d: %v", i, err)
		}
	}

	log.Printf("seeded %d rows each: users, top_ups, payments, transfers, transactions", n)
	log.Println("PIN user dummy: 123456 | phone: 080000000000 s/d 080000000099")
}

func truncateAll(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	_, err = sqlDB.Exec(`
		TRUNCATE TABLE
			transactions,
			transfers,
			payments,
			top_ups,
			users
		CASCADE
	`)
	return err
}
