# Laboratorio 11 - Mappe, Bufio, Files

## 1 (Bufio) Lettura testo da stdin su più righe

```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	fmt.Println("Inserisci testo (termina con CTRL+D):")

	testo := ""
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		testo += scanner.Text() + "\n"
	}

	fmt.Print("Testo letto:\n", testo)

}
```


## 2 (Mappe) Qual è l'output?

Analizziamo l'output del seguente programma.

```go
package main

import "fmt"

func main() {
	mappa := make(map[string]int)
	// equivalente a: mappa := map[string]int{}

	mappa["A"] = 10
	mappa["B"] -= 5
	mappa["D"] = mappa["E"] + 5
	if mappa["F"] == 0 {
	
		fmt.Printf("F è presente con valore %d\n", mappa["F"])
	
	} else {
	
		fmt.Print("F non è presente\n")
	
	}

	fmt.Println("Elementi in mappa:")
	
	for k := range mappa {

		fmt.Printf("Chiave: %s - Valore: %d\n", k, mappa[k])
		
	}

	fmt.Println("Numero elementi in mappa:", len(mappa))
}
```

## 3 (Mappe) Qual è l'output?

Analizziamo l'output del seguente programma.

```go
package main

import "fmt"

func main() {
	mappa := make(map[string]int)
	// equivalente a: mappa := map[string]int{}

	mappa["A"] = 10
	mappa["B"] -= 5
	mappa["D"] = mappa["E"] + 5
	
	if v, ok := mappa["C"]; ok {
		fmt.Printf("C è presente con valore %d\n", v)
	} else {
		fmt.Print("C non è presente\n")
	}
	if v, ok := mappa["B"]; ok {
		fmt.Printf("B è presente con valore %d\n", v)
	} else {
		fmt.Print("B non è presente\n")
	}

	delete(mappa, "B")
	
	mappa["A"] += 100
	
	fmt.Println("Elementi in mappa:")
	
	for k := range mappa {
		fmt.Printf("Chiave: %s - Valore: %d\n", k, mappa[k])
	}
}
```

## 4 (Mappe) Qual è l'output?

Analizziamo l'output del seguente programma.

```go
package main

import (
	"fmt"
)

func add(m map[string]int) {
	m["a"] += 1
}

func main() {
	//var m map[string]int
	m := make(map[string]int)
	m["a"]++
	add(m)
	fmt.Println(m["a"])
}
```


## 5 (Mappe) Qual è l'output?

Analizziamo l'output del seguente programma.

```go
package main

import (
	"fmt"
)

var (
	nominativi = map[string]string{"023314944": "Mario Rossi", 
		"024158685": "Carlo Bianchi", "026424971": "Giuseppe Verdi", 
		"0269001634": "Carlo Bianchi", "026691369": "Mario Rossi",
		"0248704925": "Carlo Bianchi", "023554756": "Giuseppe Verdi"}
)

func main() {
	numeriTelefonici := make(map[string]string)
	for k, v := range nominativi {
		numeriTelefonici[v] = k
	}
	for k, v := range numeriTelefonici {
		fmt.Printf("Nominativo: %v\nNumero telefonico: %v\n\n", k, v)
	}
}
```
## 6 (Mappe) Qual è l'output?

Analizziamo l'output del seguente programma.

```go
package main

import (
	"fmt"
)

var (
	nominativi = map[string]string{"023314944": "Mario Rossi", 
		"024158685": "Carlo Bianchi", "026424971": "Giuseppe Verdi", 
		"0269001634": "Carlo Bianchi", "026691369": "Mario Rossi",
		"0248704925": "Carlo Bianchi", "023554756": "Giuseppe Verdi"}
)

func main() {
	numeriTelefonici := make(map[string][]string)
	for k, v := range nominativi {
		numeriTelefonici[v] = append(numeriTelefonici[v], k)
	}
	for k, v := range numeriTelefonici {
		fmt.Printf("Nominativo: %v\nNumero telefonico: %v\n\n", k, v)
	}
}
```

# Esercizi Pratici

## 1 (Mappe) Istogramma a barre orizzontali (1)

Scrivere un programma che: 
1. legga da **standard input** un testo su più righe (alcune delle quali possono essere delle righe vuote (`""`));
2. termini la lettura quando, premendo la combinazione di tasti `Ctrl+D`, viene inserito da **standard input** l'indicatore End-Of-File (EOF);
3. come mostrato nell'**Esempio di esecuzione**, stampi un istogramma a barre orizzontali per rappresentare il numero di occorrenze di ogni lettera presente nel testo letto:
* una lettera è un carattere il cui codice Unicode, se passato come argomento alla funzione `func IsLetter(r rune) bool` del package `unicode`, fa restituire `true` alla funzione;
* le lettere minuscole sono da considerarsi diverse dalle lettere maiuscole; 
* ogni barra viene rappresentata utilizzando il carattere asterisco (`*`); se il numero di occorrenze della lettera `e` è per esempio `9`, la barra corrispondente sarà formata da `9` caratteri `*`.    

Oltre alla funzione `main()`, devono essere definite ed utilizzate almeno le seguenti funzioni:
* una funzione `LeggiTesto() string` che legge da **standard input** un testo su più righe (alcune delle quali possono essere delle righe vuote (`""`)) e terminato dall'indicatore EOF, restituendo un valore `string` in cui è memorizzato il testo letto;
* una funzione `Occorrenze(s string) map[rune]int`  che riceve in input un valore `string` nel parametro `s` e restituisce un valore `map[rune]int` in cui, per ogni lettera presente in `s`, è memorizzato il numero di occorrenze della lettera in `s`.

##### Esempio d'esecuzione:

```text
$ go run istogrammaV1.go
TESTO di prova
disposto su più righe!
Istogramma:
i: ****
a: *
h: *
d: **
r: **
g: *
e: *
p: ***
s: ***
t: *
u: *
o: ***
E: *
S: *
O: *
v: *
ù: *
T: **
```
## 2 (Mappe) Istogramma a barre orizzontali (2)


Si estenda il programma precedente facendo in modo che le barre siano stampate a partire da quella associata alla lettera con codice Unicode più piccolo fino a quella associata alla lettera con codice Unicode più grande.    

Oltre alla funzione `main()`, e alle funzioni `LeggiTesto() string` e `Occorrenze(s string) map[rune]int` deve essere definita ed utilizzata almeno la seguente funzione:

* una funzione `StampaIstogramma(occorrenze map[rune]int)` che riceve in input un valore `map[rune]int` nel parametro `occorrenze`, in cui ad una data lettera è associato un dato numero di occorrenze, e stampa l'istogramma relativo alle lettere presenti come valori chiave in `occorrenze` in ordine lessicografico.

*Suggerimenti*: 
* Si consideri il seguente programma.

```go
package main

import (
        "fmt"
)

func main() {

        capitali := map[string]string{"Austria": "Vienna", "Italia": "Roma",
        "Giappone": "Tokio", "Francia": "Parigi"}

        for _, v := range capitali {
                fmt.Println(v)
        }
}
```
Output:
```text 
Vienna
Roma
Tokio
Parigi
```

Il programma stampa a video i nomi delle capitali europee memorizzati in `capitali` in ordine non alfabetico.


Modifichiamo il programma nel seguente modo:

```go

package main

import (
        "fmt"
        "sort"
)

func main() {

        capitali := map[string]string{"Francia": "Parigi", "Italia": "Roma",
        "Giappone": "Tokio", "Austria": "Vienna"}

        valori := []string{} //slice ausiliaria per fare l'ordinamento

        for _,k := range capitali {
                valori = append(valori, k)
        }

        sort.Strings(valori)

        for _,v := range(valori) {

                fmt.Println(v)

        }

}

```
Per ottenere il seguente output:
```text 
Parigi
Roma
Tokio
Vienna
```

* Le lettere associate alle barre possono quindi essere ordinate in senso crescente utilizzando una slice ausiliaria sulle *chiavi* della mappa corrispondente. Si utilizzino quindi la funzione `sort.Strings`, la conversione da `[]runes` a `string` per creare la slice ausiliaria per fare il sorting, e la conversione da `string` a `[]runes` per stampare la mappa.

##### Esempio d'esecuzione:

```text
$ go run istogramma.go
Ciao,
come stai?
Occorrenze:
C: *
a: **
c: *
e: *
i: **
m: *
o: **
s: *
t: *

$ cat test
Ciao,
come stai?
Tutto bene?
Spero di sì :-)
$ go run istogramma.go < test
Occorrenze:
C: *
S: *
T: *
a: **
b: *
c: *
d: *
e: ****
i: ***
m: *
n: *
o: ****
p: *
r: *
s: **
t: ***
u: *
ì: *
```

## 3 (Mappe) Ripetizioni

Scrivere un programma che:
* legga da **standard input** un testo su più righe (alcune delle quali possono essere delle righe vuote (`""`));
* termini la lettura quando, premendo la combinazione di tasti `Ctrl+D`, viene inserito da **standard input** l'indicatore End-Of-File (EOF);
* stampi a video le seguenti informazioni relative al testo letto:
  1. Il numero di parole distinte presenti nel testo (una parola è una stringa interamente definita da caratteri il cui codice Unicode, se passato come argomento alla funzione `func IsLetter(r rune) bool`, fa restituire `true` alla funzione).
  2. La lista di parole distinte presenti nel testo, riportando per ogni parola il relativo numero di occorrenze nel testo (cfr. **Esempio d'esecuzione**).

Oltre alle funzione `main()`, devono essere definite ed utilizzate almeno le seguenti funzioni:
* una funzione `LeggiTesto() string` che legge da **standard input** un testo su più righe (alcune delle quali possono essere delle righe vuote (`""`)) e terminato dall'indicatore EOF, restituendo un valore `string` in cui è memorizzato il testo letto;
* una funzione `SeparaParole(s string) []string` che riceve in input un valore `string` nel parametro `s` e restituisce un valore `[]string` in cui sono memorizzate tutte le parole presenti in `s`;
* una funzione `ContaRipetizioni(sl []string) map[string]int` che riceve in input un valore `[]string` nel parametro `sl` e restituisce un valore `map[string]int` in cui, per ogni parola presente in `sl`, è memorizzato il numero di occorrenze della parola in `sl`.

##### Esempio d'esecuzione:

```text
$ go run ripetizioni.go
Ciao come stai?
io sto bene, tu?            
anche io sto bene, grazie
Parole distinte: 9
io: 2
sto: 2
tu: 1
anche: 1
come: 1
stai: 1
bene: 2
grazie: 1
Ciao: 1
```
## 4 (Mappe) Sottosequenze

Scrivere un programma che:
* legga da **riga di comando** una sequenza `s` di valori che rappresentano caratteri appartenenti all'alfabeto inglese (e quindi codificati all'interno dello standard US-ASCII (integrato nello standard Unicode));
* stampi a video tutte le sottosequenze di caratteri presenti in `s` che:
  1. iniziano e finiscono con lo stesso carattere; 
  2. sono formate da almeno 3 caratteri.

Ciascuna sottosequenza deve essere stampata un'unica volta, riportando il relativo numero di occorrenze della sottosequenza in `s` (cfr. **Esempio d'esecuzione**).

Se non esistono sottosequenze che soddisfano le condizioni 1 e 2, il programma non deve stampare nulla.

Si noti che una sottosequenza può essere contenuta in un'altra sottosequenza più grande.

Si assuma che la sequenza di valori specificata a riga di comando sia nel formato corretto e includa almeno 3 caratteri.

##### Esempio d'esecuzione:

```text
$ go run sottosequenze.go a b b a b b a
a b b a -> Occorrenze: 2
a b b a b b a -> Occorrenze: 1
b b a b -> Occorrenze: 1
b b a b b -> Occorrenze: 1
b a b -> Occorrenze: 1
b a b b -> Occorrenze: 1

$ go run sottosequenze.go a b c a c b a
a b c a c b a -> Occorrenze: 1
b c a c b -> Occorrenze: 1
c a c -> Occorrenze: 1
a c b a -> Occorrenze: 1
a b c a -> Occorrenze: 1

$ go run sottosequenze.go e a b c a c f
c a c -> Occorrenze: 1
a b c a -> Occorrenze: 1

$ go run sottosequenze.go e a b b c a b c b f
a b b c a -> Occorrenze: 1
b b c a b -> Occorrenze: 1
b b c a b c b -> Occorrenze: 1
b c a b -> Occorrenze: 1
b c a b c b -> Occorrenze: 1
c a b c -> Occorrenze: 1
b c b -> Occorrenze: 1

$ go run sottosequenze.go a b c c e

```

Siccome le mappe non sono strutture ordinate, il vostro output potrà presentare le sottosequenze in ordine diverso. L'importante è che ci siano tutte e con il giusto numero di occorrenze.

## 5 (Mappe) Ripetizioni


Scrivere un programma che: 

1. legga da **standard input** un testo su più righe (alcune delle quali possono essere delle righe vuote (`""`));

2. termini la lettura quando, premendo la combinazione di tasti `Ctrl+D`, viene inserito da **standard input** l'indicatore End-Of-File (EOF);

Il programma deve stampare:

1. Il numero di parole distinte presenti nel testo (una parola è una stringa interamente definita da caratteri il cui codice Unicode, se passato come argomento alla funzione `func IsSpace(r rune) bool` del package `unicode`, fa restituire `false` alla funzione) ed esclude la punteggiatura (`,`,`;`,`.`,`:`).

2. La lista di parole distinte presenti nel testo in ordine alfabetico, riportando per ogni parola ripetuta il relativo numero di occorrenze (cfr. **Esempio d'esecuzione**).

*Suggerimento:* E' possibile ordinare alfabeticamente una slice di stringe utilizzando il metodo `sort.Strings(sliceDiStringhe)` del package `sort`.

##### Esempio d'esecuzione:

```text
$ cat testo.txt 
Lontano, nei dimenticati spazi non segnati nelle carte geografiche 
dell'estremo limite della Spirale Ovest della Galassia, c'è un piccolo 
e insignificante sole giallo.
A orbitare intorno a esso, alla distanza di centoquarantanove milioni 
di chilometri, c'è un piccolo, trascurabilissimo pianeta azzurro–verde, 
le cui forme di vita, discendenti dalle scimmie, sono così incredibilmente
primitive che credono ancora che gli orologi da polso digitali siano
un'ottima invenzione.

Guida galattica per gli autostoppisti

$ go run ripetizioni.go < testo.txt

Totale parole distinte: 61
Occorrenze:
A: 2
ALLA: 1
ANCORA: 1
AUTOSTOPPISTI: 1
AZZURRO–VERDE: 1
C'È: 2
CARTE: 1
CENTOQUARANTANOVE: 1
CHE: 2
CHILOMETRI: 1
COSÌ: 1
CREDONO: 1
CUI: 1
DA: 1
DALLE: 1
DELL'ESTREMO: 1
DELLA: 2
DI: 3
DIGITALI: 1
DIMENTICATI: 1
DISCENDENTI: 1
DISTANZA: 1
E: 1
ESSO: 1
FORME: 1
GALASSIA: 1
GALATTICA: 1
GEOGRAFICHE: 1
GIALLO: 1
GLI: 2
GUIDA: 1
INCREDIBILMENTE: 1
INSIGNIFICANTE: 1
INTORNO: 1
INVENZIONE: 1
LE: 1
LIMITE: 1
LONTANO: 1
MILIONI: 1
NEI: 1
NELLE: 1
NON: 1
ORBITARE: 1
OROLOGI: 1
OVEST: 1
PER: 1
PIANETA: 1
PICCOLO: 2
POLSO: 1
PRIMITIVE: 1
SCIMMIE: 1
SEGNATI: 1
SIANO: 1
SOLE: 1
SONO: 1
SPAZI: 1
SPIRALE: 1
TRASCURABILISSIMO: 1
UN: 2
UN'OTTIMA: 1
VITA: 1
``` 


## 6 (Mappe) Lettura di file 'PPM'

I file `PPM` sono file di testo in cui sono memorizzati (in formato testuale) i dati che definiscono un'immagine scomposta in pixel.
Il pixel è il più piccolo elemento grafico visibile sullo schermo, corrispondente a un punto luminoso; ciascuno dei punti di cui si compone un'immagine digitale.

`test.ppm` è un esempio di file in formato `PPM`:
```text
$ cat test.ppm
P3
4 2
240
200 100 100
100 200 200
240 240 240
130 130 145
100 100 100
80 100 120
40 60 50
10 20 30
```

* `P3` (prima riga) indica che le triple di interi specificate in modo testuale su ciascuna riga del file, dalla quarta in poi, indicano il valore di rosso, verde e blue da considerare per la colorazione di un pixel dell'immagine in base al modello RGB. RGB è un modello di colori di tipo additivo che permette di specificare il colore di un pixel come somma dei tre colori Rosso (Red), Verde (Green) e Blu (Blue).

* 4 e 2 (seconda riga) indicano che l'immagine è larga 4 pixel e alta 2 pixel:
    1. le righe dalla quarta alla settima specificano la colorazione dei 4 pixel che definiscono la parte più alta dell'immagine, da sinistra verso destra guardando l'immagine;
    1. le righe dall'ottava all'undicesima specificano la colorazione dei 4 pixel che definiscono la parte più bassa dell'immagine, da sinistra verso destra guardando l'immagine.

* 240 (terza riga) è il massimo valore specificato per un colore di un pixel dell'immagine.


Scrivere un programma che: 

1. legga da **standard input** un testo su più righe (alcune delle quali possono essere delle righe vuote (`""`));

2. termini la lettura quando, premendo la combinazione di tasti `Ctrl+D`, viene inserito da **standard input** l'indicatore End-Of-File (EOF);
 
Sia `immagine.ppm` il nome di un file `PPM` memorizzato nella stessa directory in cui è memorizzato il programma, si utilizzi la redirezione dell'input per fornire il contenuto del file in input al programma.

In base ai dati memorizzati nel file `immagine.ppm`, il programma deve gestire in modo opportuno tale struttura dati. A tale scopo si definiscano un tipo `RGB` in grado di rappresentare un pixel (tripla di valori interi positivi) ed un tipo `Immagine` in grado di contenere informazioni relative alla dimensione di un'immagine (larghezza e altezza) e alla sequenza di pixel che la compongono.

In particolare, il programma deve:

1. Leggere il contenuto di `immagine.ppm`.

2. Dichiarare una nuova variabile `immagine` di tipo `Immagine`.

2. Leggere dal file un valore di tipo `string` (`P3` nell'esempio relativo al file `test.ppm`) e ignorarlo.

3. Leggere dal file due valori `uint` che rappresentano la larghezza e l'altezza dell'immagine e memorizzarli in `immagine`.

4. Leggere dal file un valore `uint` (`240` nell'esempio relativo al file `test.ppm`) e ignorarlo.

5. Leggere iterativamente 3 valori `uint` dal file e:
    1. Creare una istanza di una variabile di tipo `RGB` avente come campi i 3 valori appena letti (pixel).
    2. Aggiungere il pixel a `immagine`.

6. Stampare il contenuto di `immagine` come da **Esempio d'esecuzione**.
 
Oltre alla funzione `main()`, devono essere definite ed utilizzate almeno le seguenti funzioni:

* una funzione `LeggiFilePPM() (immagine Immagine)` che restituisce un'istanza del tipo `Immagine` nella variabile `immagine` inizializzata in base ai dati memorizzati nel file `PPM`;    
     
##### Esempio d'esecuzione:

```text
$ go run image.go test.ppm 
Immagine letta: {4 2 [{200 100 100} {100 200 200} {240 240 240} {130 130 145} {100 100 100} {80 100 120} {40 60 50} {10 20 30}]}```
```