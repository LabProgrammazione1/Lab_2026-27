# Laboratorio 10 - Metodi, Ricorsione

## 0) Esempio: Funzioni, Metodi e Interfacce

```go
package main

import "fmt"

type rect struct {
    width, height int
}

func area(r rect) int {
    return r.width * r.height
}

func perim(r rect) int {
    return 2*r.width + 2*r.height
}

func main() {
    r := rect{width: 10, height: 5}

    fmt.Println("area: ", area(r))
    fmt.Println("perim:", perim(r))
}
```

```go
package main

import "fmt"

type rect struct {
    width, height int
}

func (r rect) area() int {
    return r.width * r.height
}

func (r rect) perim() int {
    return 2*r.width + 2*r.height
}

func main() {
    r := rect{width: 10, height: 5}

    fmt.Println("area: ", r.area())
    fmt.Println("perim:", r.perim())
}
```

### Interfacce

Un'interfaccia descrive un insieme di metodi. Il tipo `rect` soddisfa l'interfaccia `Figura` perché implementa i metodi `Area` e `Perimetro`; non serve dichiararlo esplicitamente.

```go
package main

import "fmt"

type Figura interface {
	Area() int
	Perimetro() int
}

type rect struct {
	width, height int
}

func (r rect) Area() int {
	return r.width * r.height
}

func (r rect) Perimetro() int {
	return 2*r.width + 2*r.height
}

func stampaMisure(f Figura) {
	fmt.Println("area:", f.Area())
	fmt.Println("perimetro:", f.Perimetro())
}

func main() {
	var f Figura = rect{width: 10, height: 5}
	stampaMisure(f)
}
```
## 1) Metodi - Carte da gioco

Si consideri il seguente programma per la  rappresentazione e gestione di carte da gioco "francesi" (Esercizio1, Lezione 9).
Trasformare le funzioni `Mischia`, `Preleva` e `Riponi` del seguente codice in Metodi.

```go
package main

import "fmt"
import "math/rand"

type CartaDaGioco struct {
	simbolo string
	seme string
}

type Mazzo struct {
	carte []CartaDaGioco
	ncarte int
}

var semi = [4]string{"quadri", "picche", "cuori", "fiori"}
var simboli = [10]string{"asso", "due", "tre", "quattro", "cinque", "sei", "sette", "fante", "donna", "re"}

//crea una carta da gioco: restituisce la carta da gioco dato il seme e il simbolo
func CreaCarta(simbolo, seme string) CartaDaGioco {
	return CartaDaGioco{simbolo, seme}
}

//crea e restituisce un mazzo di 40 carte da gioco
func CreaMazzo() Mazzo {
	tmp := make([]CartaDaGioco, 40)
	k := 0	
	for i:=0; i<4; i++ {
		for j:=0; j<10; j++{
			carta := CreaCarta(simboli[j], semi[i])
			tmp[k] = carta
			k++
		}
	}
	mazzo := Mazzo{carte:tmp, ncarte:40} 
	return mazzo
}


//mischia un mazzo di carte, usando il pacchetto "math/rand"
func Mischia(m Mazzo){
	for i := range m.carte {
		j := rand.Intn(i + 1)
		m.carte[i], m.carte[j] = m.carte[j], m.carte[i]
	}
}

//simula il prelievo di una carta dalla cima di un mazzo;
//restituisce la tripla (c,m,nil), dove c è la carta
//in cima al mazzo, m è un mazzo senza c, se il mazzo non è vuoto;
//restituisce (c,m,err), dove c ed m sono arbitrari, ed err è un
//valore diverso da nil, altrimenti
func Preleva(m Mazzo) (CartaDaGioco, Mazzo, error) {
	if m.ncarte > 0 { 
		prelevata := m.carte[0]
		m.carte = m.carte[1:len(m.carte)]
		m.ncarte--
		return prelevata, m, nil
	} else {
		var empty_m Mazzo 
		return CartaDaGioco{"", ""}, empty_m, fmt.Errorf("Mazzo Terminato")
	}
}

//simula la posa di una carta in cima ad un mazzo
//restituisce la coppia (m,nil), dove m è un mazzo con l'aggiunta di
//c, se il mazzo non è pieno;
//restituisce (m,err), con m arbitrario ed err un valore diverso da
//nil, altrimenti
func Riponi(m Mazzo, c CartaDaGioco) (Mazzo, error) {
	if m.ncarte < 40 {
		m.carte = append([]CartaDaGioco{c}, m.carte...)
		m.ncarte++
		return m, nil
	} else {
		return m, fmt.Errorf("Mazzo Pieno")
	}
}

func main() {
	
	mazzo := CreaMazzo()
	
	fmt.Println(mazzo)
	fmt.Println()
	
	Mischia(mazzo)
	fmt.Println(mazzo)

	carta, mazzo, _ := Preleva(mazzo)
	fmt.Println()
	fmt.Println(carta)
	fmt.Println(mazzo)

	mazzo, _ = Riponi(mazzo, carta)
	fmt.Println()
	fmt.Println(mazzo)

	mazzo, _ = Riponi(mazzo, carta)
	fmt.Println()
	fmt.Println(mazzo)
}

```

## 2) Ricorsione - Potenze

La seguente funzione `Pow` calcola ricorsivamente `x` elevato a `n`

```text
x^0 = 1               --- caso base
x^n = x * x^(n-1)     
```

```go
package main

import "fmt"

func Pow(x float64, n uint) float64 {
	// TODO: implementare la funzione.
}

func main() {
	fmt.Println(Pow(2,4))
}

```

## 2bis) Ricorsione - Potenze (2)

La stessa funzione può essere scritta in modo più efficiente:

```text
x^0 = 1               --- caso base
x^n = (x^(n/2))^2     se n > 0 e n è pari
x^n = x * x^(n-1)     se n > 0 e n è dispari
```

```go
package main

import "fmt"

func Pow(x float64, n uint) float64 {
	// TODO: implementare la funzione.
}

func main() {
	fmt.Println(Pow(2,4))
}

```

## 3) Ricorsione - Valore minimo di una slice

Definire una funzione ricorsiva che restituisca il valore minimo contenuto in una slice non vuota di interi. Si assuma che la slice abbia almeno un elemento.

Suggerimento: il caso base è una slice con un solo elemento. Nel passo ricorsivo, confrontare il primo elemento con il minimo della parte restante.

```go
func Min(slice []int) int {
	// TODO: implementare la funzione ricorsivamente.
}
```
## 4) Ricorsione - Merge Sort

L'algoritmo Merge Sort ordina una slice dividendola ricorsivamente in due metà. Quando le metà sono ordinate, la funzione merge le combina in un'unica sequenza ordinata.

Completare il corpo della funzione ricorsiva mergeSort.

```go
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run mergesort.go <intero> [<intero> ...]")
		return
	}

	values := make([]int, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		value, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Valore non valido %q: inserire interi.\n", arg)
			os.Exit(1)
		}
		values = append(values, value)
	}

	mergeSort(values)
	fmt.Println(values)
}

func mergeSort(slice []int) {
	// TODO: implementare Merge Sort ricorsivamente.
}

// Combina le due metà già ordinate: slice[:mid] e slice[mid:].
func merge(slice []int, mid int) {
	merged := make([]int, 0, len(slice))
	left, right := slice[:mid], slice[mid:]

	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			merged = append(merged, left[i])
			i++
		} else {
			merged = append(merged, right[j])
			j++
		}
	}

	merged = append(merged, left[i:]...)
	merged = append(merged, right[j:]...)
	copy(slice, merged)
}
```

Esempio di esecuzione:

```text
$ go run mergesort.go 8 3 5 1 9 2
[1 2 3 5 8 9]
```
## 5) Ricorsione - Hanoi Towers

La Torre di Hanoi è un rompicapo matematico composto da tre paletti e un certo numero di dischi di grandezza decrescente. Il gioco inizia con tutti i dischi incolonnati su un paletto in ordine decrescente, in modo da formare un cono. Lo scopo del gioco è portare tutti i dischi su un paletto diverso, potendo spostare solo un disco alla volta e potendo mettere un disco solo su un altro disco più grande, mai su uno più piccolo. In sintesi:

1. Può essere mosso solo un disco alla volta
2. Ogni mossa consiste nello spostare un disco da una delle pile ad un'altra o su un paletto vuoto
3. Non è possibile posizionare un disco più grande su uno più piccolo

<!---
![hanoi](hanoi.gif)>
-->

<img src="hanoi.gif">

Implementazione ricorsiva del gioco delle "Hanoi Towers"; le tre torri (di partenza, di arrivo, di appoggio) sono denotate da tre etichette (stringhe): `from`, `to`, `spare`

<!---
![hanoi_recursion](recursive_hanoi.svg)
-->
<img src="recursive_hanoi2.png">

```go
package main

import "fmt"

// stampa una mossa singola (spostamento di un singolo disco da from a to) -- definito per convenienza
func moveOneDisk(from, to string) {
	// TODO: implementare la funzione.
}

// MoveDisks stampa ricorsivamente le singole mosse necessarie per spostare n dischi da from a to usando spare come supporto
func MoveDisks(n int, from, to, spare string) {
	// TODO: implementare la funzione.
}

func main() {
  // illustra le mosse necessarie per spostare 4 dischi da "from" a "to" usando "spare"
  MoveDisks(4, "primo", "ultimo", "centro")
}

```

## 6) Ricorsione - Power Set

Calcolare l'insieme di tutti i sotto-insiemi di un insieme dato (Power Set). Si usino insiemi di interi, ma potrebbero essere di qualsiasi altro tipo.

Ad es., se `A = {1,2,3,4}`, allora `powset(A)` è dato da:

```text
{}, {1}, {2}, {1,2}, {3}, {1,3}, {2,3}, {1,2,3}, {4}, {1,4}, {2,4}, {1,2,4}, {3,4}, {1,3,4}, {2,3,4}, {1,2,3,4} 
```

***NOTA*** Un insieme è rappresentato come slice di int ([]int) tuttavia l'ordine degli elementi nella slice, così come eventuali ripetizioni, non contano


```go
package main

import "fmt"

func PowSet(set []int) (pset [][]int) {
	// TODO: implementare la funzione.
}

func main() {
   set := []int{1, 2, 3, 4}
   fmt.Println(PowSet(set))

}
```

### Power Set: Albero di Ricorsione

```text
PowSet([1,2,3])
│
└── PowSet([1,2])
    │
    └── PowSet([1])
        │
        └── PowSet([])
```

#### Caso Base
```text
PowSet([]) → [ [] ]
```

#### Livello 1
```text
PowSet([1])
│
├─ smaller = [ [] ]
├─ add 1 to each subset → [ [1] ]
└─ result = [ [1], [] ]
```

#### Livello 2
```text
PowSet([1,2])
│
├─ smaller = [ [1], [] ]
├─ add 2 →
│   ├─ [2,1]
│   └─ [2]
└─ result = [ [2,1], [2], [1], [] ]
```

#### Livello 3
```text
PowSet([1,2,3])
│
├─ smaller = [ [2,1], [2], [1], [] ]
├─ add 3 →
│   ├─ [3,2,1]
│   ├─ [3,2]
│   ├─ [3,1]
│   └─ [3]
└─ result =[ [3,2,1],
     		 [3,2],
     		 [3,1],
     		 [3],
     		 [2,1],
     		 [2],
     		 [1],
     		 [] ]
```
# Altri Esercizi Pratici

## 1) Sottosequenze

Scrivere un programma che legga da **riga di comando** una sequenza di numeri interi e stampi tutte le sottosequenze che iniziano e finiscono con lo stesso numero. Ciascuna sottosequenza deve essere stampata su una riga diversa.

##### Esempio:
 
Se la sequenza di input è `1 2 3 -14 2 5`, l'unica sottosequenza è `2 3 -14 2`. Se la sequenza di input è `1 2 1 2 3`, abbiamo 2 sottosequenze: `1 2 1` e `2 1 2`.

Si consideri che:

  * se a **riga di comando** non viene specificata alcuna sequenza, il programma non deve stampare nulla;
  * una sottosequenza può essere contenuta in una sottosequenza più grande;
  * le sottosequenze devono essere stampate in ordine di lunghezza (dalla più corta alla più lunga).
  
##### Esempio d'esecuzione:

```text
$ go run sottosequenze.go 1 2 3 4 2 5
2 3 4 2

$ go run sottosequenze.go 1 2 1 2 3
1 2 1
2 1 2

$ go run sottosequenze.go 1 2 -45 2 1
2 -45 2
1 2 -45 2 1

$ go run sottosequenze.go 

$ go run sottosequenze.go 10 3 12 10 4 5 13
10 3 12 10

$ go run sottosequenze.go 1 2 5 5 2 3 1
5 5
2 5 5 2
1 2 5 5 2 3 1

$ go run sottosequenze.go 1 3 2 2 3 2 2 3 1
2 2
2 3 2
2 3 2 2
3 2 2 3
2 2 3 2
2 2 3 2 2
3 2 2 3 2 2 3
1 3 2 2 3 2 2 3 1
```

## 2) Tavola pitagorica

Scrivere un programma che legga da **riga di comando** un numero intero `n` e, come mostrato nell'**Esempio di esecuzione**, stampi a video la corrispondente tavola pitagorica `n x n`.

La tavola pitagorica è una matrice di numeri naturali caratterizzata dal fatto che il valore presente nella posizione individuata dalla riga `i` e dalla colonna `j` è il prodotto di `i*j`

Oltre alla funzione `main()`, devono essere definite ed utilizzate almeno le seguenti funzioni:

* una funzione `CreaTavolaPitagorica(n int) [][]int` che riceve in input un valore `int` nel parametro `n` e restituisce un valore di tipo `[][]int` in cui sono memorizzati i valori di una tavola pitagorica `n x n`;
* una funzione `StampaTavolaPitagorica(s [][]int)` che riceve in input un valore di tipo `[][]int` nel parametro `s` e, come mostrato nell'**Esempio di esecuzione**, stampa la tavola pitagorica corrispondete ai valori memorizzati `s`.

##### Esempio d'esecuzione:

```text
$ go run tavola_pitagorica.go 5
   1    2    3    4    5 
   2    4    6    8   10 
   3    6    9   12   15 
   4    8   12   16   20 
   5   10   15   20   25 

$ go run tavola_pitagorica.go 10
   1    2    3    4    5    6    7    8    9   10 
   2    4    6    8   10   12   14   16   18   20 
   3    6    9   12   15   18   21   24   27   30 
   4    8   12   16   20   24   28   32   36   40 
   5   10   15   20   25   30   35   40   45   50 
   6   12   18   24   30   36   42   48   54   60 
   7   14   21   28   35   42   49   56   63   70 
   8   16   24   32   40   48   56   64   72   80 
   9   18   27   36   45   54   63   72   81   90 
  10   20   30   40   50   60   70   80   90  100
```









