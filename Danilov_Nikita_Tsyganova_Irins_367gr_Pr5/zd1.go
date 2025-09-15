package main

import (
	"fmt"
	"time"
)

func main() {
	zapros := make(chan string)
	go s_proc(zapros)
	select {
	case <-time.After(2 * time.Second):
		fmt.Println("Ошибка.Время на выполнение запроса превышено")
	case result := <-zapros:
		fmt.Printf("Результат:", result)
	}
}

func s_proc(zapros chan<- string) {
	time.Sleep(3 * time.Second)
	zapros <- "Информация"
}