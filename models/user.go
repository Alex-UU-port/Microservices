package models

import (
	"fmt"
	"net/mail"
	"strings"
)

// User — модель пользователя.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate проверяет корректность полей пользователя.
// Возвращает ошибку с понятным описанием, если что-то не так.
func (u *User) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)

	if u.Name == "" {
		return fmt.Errorf("name is required")
	}
	if len(u.Name) > 100 {
		return fmt.Errorf("name is too long (max 100 chars)")
	}

	if u.Email == "" {
		return fmt.Errorf("email is required")
	}
	// net/mail.ParseAddress — надёжнее, чем простая регулярка.
	if _, err := mail.ParseAddress(u.Email); err != nil {
		return fmt.Errorf("invalid email: %w", err)
	}

	return nil
}
