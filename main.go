package main

import "fmt"

// Summable - кастомное ограничение для типов, поддерживающих сложение.
type Summable interface {
    ~int | ~float64 // Разрешены int и float64 (включая их псевдонимы, например type MyInt int)
}

func Sum[T Summable](a, b T) T {
    return a + b
}

func main() {
    fmt.Println(Sum(5, 3))         // 8
    fmt.Println(Sum(2.5, 3.7))     // 6.2
}