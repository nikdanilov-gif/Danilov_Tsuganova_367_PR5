package main

import (
	"fmt"
	"time"
)

func main() {
	sroch:=make(chan string,5)
	nesroch:=make(chan string,5)

go func ()  {

    for {
            if len(sroch) > 0 {
                zadachi := <-sroch
                fmt.Println("Срочная задача", zadachi)
                time.Sleep(200 * time.Millisecond)
            } else {
                zadachi := <-nesroch
                fmt.Println("Обычная задача", zadachi)
                time.Sleep(500 * time.Millisecond)
            } 
    	}

	}()
	nesroch <- "Создать шаблоны"
    sroch <- "Починить упавший сервер"
	sroch <- "Срочное обновление безопасности"
    nesroch <- "Сделать мобильную версию"
    sroch <- "Починить критический баг в программе"
    nesroch <- "Почистить неиспользуемый код"
	time.Sleep(2 * time.Second)
    fmt.Println("Все задачи выполнены")
}
