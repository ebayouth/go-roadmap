package main

import "fmt"

func generate(ch chan int) {
    for i := 1; i <= 5; i++ {
        ch <- i // kirim ke ch
    }
    close(ch)
}

func square(in chan int, out chan int) {
    for num := range in {
        out <- num * num // kirim hasil ke channel lain
    }
    close(out)
}

func main() {
    ch1 := make(chan int)
    ch2 := make(chan int)

    go generate(ch1)    // goroutine pertama: generate angka
    go square(ch1, ch2) // goroutine kedua: kuadratkan angka

    for val := range ch2 {
        fmt.Println(val) // baca hasil dari ch2
    }
}
