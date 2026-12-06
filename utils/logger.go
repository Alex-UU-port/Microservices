package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"time"
)

var logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))

// AuditSink — минимальный интерфейс для durable-хранилища audit-логов
// Реализуется services.IntegrationService. Интерфейс здесь, а не в services,
// чтобы utils не зависел от services (направление зависимостей: utils -> ни от кого)
type AuditSink interface {
	UploadAuditLog(ctx context.Context, key string, payload []byte) error
}

var auditSink AuditSink

// SetAuditSink включает дублирование audit-логов в S3.
// Вызывать один раз при старте. nil — отключает (работаем только в stdout).
func SetAuditSink(s AuditSink) {
	auditSink = s
}

func SafeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("goroutine panic recovered",
					"panic", r,
					"stack", string(debug.Stack()),
				)
			}
		}()
		fn()
	}()
}

// LogUserAction — audit log мутации
// 1) всегда в stdout (slog JSON);
// 2) если auditSink установлен — дублируем в S3
// Ошибка S3 НЕ роняет операцию: пишем warning и продолжаем (graceful degradation)
func LogUserAction(action string, userID int) {
	now := time.Now().UTC()

	logger.Info("user action",
		"action", action,
		"user_id", userID,
		"ts", now.Format(time.RFC3339Nano),
	)

	if auditSink == nil {
		return
	}

	payload, err := json.Marshal(map[string]interface{}{
		"action":  action,
		"user_id": userID,
		"ts":      now.Format(time.RFC3339Nano),
	})
	if err != nil {
		logger.Warn("audit log marshal failed", "err", err)
		return
	}

	key := fmt.Sprintf("audit/%s/%d-%d.json", action, userID, now.UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := auditSink.UploadAuditLog(ctx, key, payload); err != nil {
		logger.Warn("failed to upload audit log to s3",
			"err", err,
			"key", key,
		)
	}
}

// SendNotification без изменений
func SendNotification(userID int, msg string) {
	time.Sleep(50 * time.Millisecond)
	logger.Info("notification sent",
		"user_id", userID,
		"message", msg,
		"ts", time.Now().UTC().Format(time.RFC3339Nano),
	)
}
