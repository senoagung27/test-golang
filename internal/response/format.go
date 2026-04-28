package response

import "time"

// DocTime formats times like "2021-04-01 22:21:20" for API responses.
func DocTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

type SuccessEnvelope[T any] struct {
	Status string `json:"status"`
	Result T      `json:"result"`
}

type ErrorBody struct {
	Message string `json:"message"`
}

func Success[T any](result T) SuccessEnvelope[T] {
	return SuccessEnvelope[T]{Status: "SUCCESS", Result: result}
}
