package handlers

import (
	"fmt"
	"html"
	"strconv"

	"soal-test-tahap-2-rest-api-golang/internal/models"
	"soal-test-tahap-2-rest-api-golang/internal/queue"

	"github.com/gofiber/fiber/v2"
)

// Dashboard shows Redis queue depth and pending transfers (bonus monitoring).
func (h *Handler) Dashboard(c *fiber.Ctx) error {
	if !h.CFG.MonitorDashboard {
		return c.SendStatus(fiber.StatusNotFound)
	}

	ctx := c.Context()
	depth := int64(-1)
	if h.RDB != nil {
		if d, err := queue.QueueDepth(ctx, h.RDB, h.CFG.TransferQueueKey); err == nil {
			depth = d
		}
	}

	var pending []models.Transfer
	_ = h.DB.Where("status = ?", "PENDING").Order("created_at DESC").Limit(50).Find(&pending).Error

	rows := ""
	for _, t := range pending {
		rows += fmt.Sprintf(
			"<tr><td>%s</td><td>%s</td><td>%s</td><td>%d</td><td>%s</td><td>%s</td></tr>",
			html.EscapeString(t.ID.String()),
			html.EscapeString(t.FromUserID.String()),
			html.EscapeString(t.ToUserID.String()),
			t.Amount,
			html.EscapeString(t.Status),
			html.EscapeString(t.Remarks),
		)
	}

	page := `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Transfer monitor</title>
<style>body{font-family:sans-serif;margin:24px;} table{border-collapse:collapse;} th,td{border:1px solid #ccc;padding:8px;} th{background:#eee;}</style>
</head><body>
<h1>Background transfers</h1>
<p><strong>Queue depth (` +
		html.EscapeString(h.CFG.TransferQueueKey) +
		`):</strong> ` +
		strconv.FormatInt(depth, 10) +
		`</p>
<h2>Pending transfers (DB)</h2>
<table><thead><tr><th>transfer_id</th><th>from</th><th>to</th><th>amount</th><th>status</th><th>remarks</th></tr></thead><tbody>` +
		rows +
		`</tbody></table>
</body></html>`

	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.SendString(page)
}

// QueuesStatus returns JSON metrics (optional for automation).
func (h *Handler) QueuesStatus(c *fiber.Ctx) error {
	if h.RDB == nil {
		return c.JSON(fiber.Map{"queue": h.CFG.TransferQueueKey, "depth": nil, "error": "redis unavailable"})
	}
	d, err := queue.QueueDepth(c.Context(), h.RDB, h.CFG.TransferQueueKey)
	if err != nil {
		return c.JSON(fiber.Map{"queue": h.CFG.TransferQueueKey, "depth": nil, "error": err.Error()})
	}
	var n int64
	_ = h.DB.Model(&models.Transfer{}).Where("status = ?", "PENDING").Count(&n).Error
	return c.JSON(fiber.Map{"queue": h.CFG.TransferQueueKey, "depth": d, "pending_transfers": n})
}
