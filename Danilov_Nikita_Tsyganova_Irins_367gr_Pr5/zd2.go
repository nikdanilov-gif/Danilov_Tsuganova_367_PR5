package main

import ("fmt" 
    "time"
    "os")

func main(){
    done := make(chan struct{})
go func() {
    os.Stdin.Read(make([]byte, 1 ))
    done <- struct{}{}
		}()

    fmt.Println("Программа начинает свою работу. Нажмите <Enter> для остановки.")
    tick := time.Tick(1 * time.Second)
    for countdown := 1 ; countdown > 0; countdown++ {
    fmt.Println("Сообщение<3")

    select {
    case <-tick:
    case <-done:
    fmt.Println("Программа остановлена!")
    return
		}
	}
}