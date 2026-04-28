package queue_test

import (
	"context"
	"encoding/json"
	"testing"

	"soal-test-tahap-2-rest-api-golang/internal/queue"
)

func TestTransferJobJSON(t *testing.T) {
	j := queue.TransferJob{TransferID: "a7d39cf6-44b6-41fc-b3e9-7b16df5321c5"}
	b, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	var out queue.TransferJob
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.TransferID != j.TransferID {
		t.Fatalf("roundtrip: got %q", out.TransferID)
	}
	_ = context.Background()
}
