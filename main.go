package main

import (
	"fmt"

	"go-microservice/models"
	"go-microservice/services"
)

func main() {
	svc := services.NewInMemoryUserService()

	u, err := svc.Create(models.User{Name: "Alice", Email: "alice@example.com"})
	fmt.Println("created:", u, "err:", err)

	_, err = svc.Create(models.User{Name: "", Email: "bad"})
	fmt.Println("invalid create err:", err)

	all := svc.GetAll()
	fmt.Println("all:", all)

	got, ok := svc.GetByID(1)
	fmt.Println("get id=1:", got, "ok:", ok)

	_, _ = svc.Update(1, models.User{Name: "Alice2", Email: "alice2@example.com"})
	fmt.Println("after update:", svc.GetAll())

	fmt.Println("delete err:", svc.Delete(1))
	fmt.Println("after delete:", svc.GetAll())
}
