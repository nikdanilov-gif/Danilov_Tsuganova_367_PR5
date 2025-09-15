package main

import (
	"fmt"
	"time"
)

func main() {
	zapros := make(chan string)
	
	go s_proc(zapros)

	select{
	case result := <-zapros:
	fmt.Println("Результат:", result)
	default:
	fmt.Println("файл пуст")
	}
		time.Sleep(3 * time.Second)
		select{
	case result := <-zapros:
	fmt.Println("Результат:", result)
	default:
	fmt.Println("файл пуст")
		}	 
	}


func s_proc(zapros chan<- string){
	time.Sleep(2 * time.Second)
	zapros <- "Информация"
}