package main

import (
	"fmt"
	"sync"
)

var waitGroup sync.WaitGroup

type Income struct {
	Source string
	Amount int
}

func main() {

	var bankBalance int

	var mutex sync.Mutex

	fmt.Printf("Initial account balance: $%d.00", bankBalance)
	fmt.Println()

	incomes := []Income{
		{"Main job", 5000},
		{"Gifts", 1500},
		{"Part Time Job", 2000},
		{"Investments", 800},
	}

	waitGroup.Add(len(incomes))

	for _, income := range incomes {
		go func(income Income) {
			defer waitGroup.Done()

			for week := 1; week <= 52; week++ {
				mutex.Lock()
				
				bankBalance += income.Amount
				fmt.Printf("On week %d, you earned $%d.00 from %s\n", week, income.Amount, income.Source)

				mutex.Unlock()
			}
		}(income)
	}

	waitGroup.Wait()
	fmt.Printf("Final account balance: $%d.00\n", bankBalance)
}