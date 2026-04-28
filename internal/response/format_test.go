package response_test

import (
	"testing"
	"time"

	"soal-test-tahap-2-rest-api-golang/internal/response"
)

func TestDocTime(t *testing.T) {
	ts := time.Date(2021, 4, 1, 22, 21, 20, 0, time.UTC)
	got := response.DocTime(ts)
	want := "2021-04-01 22:21:20"
	if got != want {
		t.Fatalf("DocTime: got %q want %q", got, want)
	}
}
