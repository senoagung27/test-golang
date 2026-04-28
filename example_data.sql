-- example_data.sql — sample rows for manual / integration testing.
-- Prerequisites: schema must exist (run the API once for GORM AutoMigrate, or apply migrations/001_initial.sql).
-- PIN for seeded users: 123456
--
-- Load:
--   psql "postgres://api:api@localhost:5432/wallet?sslmode=disable" -f example_data.sql
--
-- Docker + GORM (AutoMigrate di koneksi pertama, lalu pernyataan SQL ini):
--   docker compose --profile example run --rm load-example
-- Lokal:
--   go run ./cmd/loadexample -f example_data.sql

INSERT INTO users (id, first_name, last_name, phone_number, address, pin_hash, balance, created_at, updated_at)
VALUES
(
  'bc1c823e-b0fb-4b20-88c0-dff25e283252',
  'Guntur',
  'Saputro',
  '0811255501',
  'Jl. Kebon Sirih No. 1',
  '$2a$10$R3mieGYyWc5CSG.gYzPSq.EDvUjTuK8mIyUczS.4DZE.DhmPa3x/y',
  500000,
  NOW(),
  NOW()
),
(
  'b7342e8e-e8e7-4a5d-873e-b1b1bfcdeddb',
  'Budi',
  'Penerima',
  '0811999888',
  'Jl. Contoh No. 2',
  '$2a$10$R3mieGYyWc5CSG.gYzPSq.EDvUjTuK8mIyUczS.4DZE.DhmPa3x/y',
  0,
  NOW(),
  NOW()
)
ON CONFLICT (id) DO UPDATE SET
  first_name = EXCLUDED.first_name,
  last_name = EXCLUDED.last_name,
  phone_number = EXCLUDED.phone_number,
  address = EXCLUDED.address,
  pin_hash = EXCLUDED.pin_hash,
  balance = EXCLUDED.balance,
  updated_at = NOW();

-- Optional: mirror one successful top-up + ledger line (IDs from the brief).
INSERT INTO top_ups (id, user_id, amount, created_at)
VALUES (
  '201ddde1-f797-484b-b1a0-07d1190e790a',
  'bc1c823e-b0fb-4b20-88c0-dff25e283252',
  500000,
  TIMESTAMPTZ '2021-04-01 22:21:21Z'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO transactions (
  id, user_id, status, transaction_type, amount, remarks, balance_before, balance_after,
  top_up_id, payment_id, transfer_id, created_at
)
VALUES (
  'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaa0001',
  'bc1c823e-b0fb-4b20-88c0-dff25e283252',
  'SUCCESS',
  'CREDIT',
  500000,
  '',
  0,
  500000,
  '201ddde1-f797-484b-b1a0-07d1190e790a',
  NULL,
  NULL,
  TIMESTAMPTZ '2021-04-01 22:21:21Z'
)
ON CONFLICT (id) DO NOTHING;
