package main

import (
	"fmt"
	"os"
)

const SEPARATORE = " "

func main() {
	sequenzaInput := os.Args[1:]
	sottosequenze := GeneraSottosequenze(sequenzaInput)
	StampaSottosequenze(sottosequenze)
}

func GeneraSottosequenze(sequenza []string) (sottosequenze map[string]int) {
	sottosequenze = make(map[string]int)
	for i := 0; i < len(sequenza)-1; i++ {
		for j := i + 1; j < len(sequenza); j++ {
			if sequenza[i] == sequenza[j] {
				var sottosequenza string
				for k := i; k < j+1; k++ {
					sottosequenza += sequenza[k] + SEPARATORE
				}
				sottosequenza = sottosequenza[:len(sottosequenza)-1]
				sottosequenze[sottosequenza]++
			}
		}
	}
	return
}

func StampaSottosequenze(sottosequenze map[string]int) {

	lunghezzaMassima := 0
	for k := range sottosequenze {
		lunghezza := len(k)
		if lunghezzaMassima < lunghezza {
			lunghezzaMassima = lunghezza
		}
	}

	for lunghezza := 2; lunghezza <= lunghezzaMassima; lunghezza++ {
		for k := range sottosequenze {
			if lunghezza == len(k) {
				fmt.Println(k)
			}
		}
	}

}