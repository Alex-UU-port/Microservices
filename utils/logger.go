package utils

import (
	"log/slog"
	"os"
	"runtime/debug"
	"time"
)

// logger — общий структурированный логгер (JSON в stdout).
// JSON парсинг: jq, Loki, ELK и т.п.
var logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))

// SafeGo запускает fn в отдельной горутине с recover().
// Паника в горутине НЕ роняет процесс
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

// LogUserAction — audit log мутаций пользователя
// Вызывать ТОЛЬКО для CREATE/UPDATE/DELETE, не для чтения.
func LogUserAction(action string, userID int) {
	logger.Info("user action",
		"action", action,
		"user_id", userID,
		"ts", time.Now().UTC().Format(time.RFC3339Nano),
	)
}

// SendNotification — имитация отправки уведомления (email, push, webhook).
// time.Sleep нужен, чтобы наглядно демонстрировать асинхронность:
// HTTP-ответ должен вернуться быстрее, чем этот сон.
func SendNotification(userID int, msg string) {
	time.Sleep(50 * time.Millisecond)
	logger.Info("notification sent",
		"user_id", userID,
		"message", msg,
		"ts", time.Now().UTC().Format(time.RFC3339Nano),
	)
}
