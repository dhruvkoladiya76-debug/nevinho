package main

import "fmt"

func calculate(a, b float64, op string) (float64, error) {
    switch op {
    case "+":
        return a + b, nil
    case "-":
        return a - b, nil
    case "*":
        return a * b, nil
    case "/":
        if b == 0 {
            return 0, fmt.Errorf("division by zero")
        }
        return a / b, nil
    default:
        return 0, fmt.Errorf("invalid operator")
    }
}

func main() {
    fmt.Println(calculate(10, 5, "+"))
    fmt.Println(calculate(10, 5, "-"))
    fmt.Println(calculate(10, 5, "*"))
    fmt.Println(calculate(10, 5, "/"))
    fmt.Println(calculate(10, 0, "/"))
}
