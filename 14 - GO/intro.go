package main

import (
	"errors"
	"fmt"
	"math"
)

// no need to import this file into the main file since we are in the same package
// but we DO need to run command "go run ." so we consider all the files inside

type printFunction func(string) bool

/*************** INTERFACES **************/
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

/*************** ERRORS **************/
//another way to define a custom error
type MyCustomErr struct {
	lineno uint
	msg    string
}

func (e MyCustomErr) Error() string {
	return fmt.Sprintf("Error line %d: %s", e.lineno, e.msg)
}

func Intro() {
	fmt.Println("Hello world")
	x := int64(50)
	fmt.Println(x)

	var counter1, counter2 int
	fmt.Println(counter1 + counter2)

	var y int = 5
	//var p *int = &y
	p := &y //automatically sets p as pointer
	fmt.Println(y)
	fmt.Println(*p)

	y = 0

	fmt.Println(y)
	fmt.Println(*p)

	//arrays

	var arr [4]int

	arr = [4]int{0, 1, 2, 3}

	arr2 := [4]int{4, 5, 6} //only 3 values specified.. what would happen?
	fmt.Println(arr)
	fmt.Println(arr2) //the 4th element was not specified, so its the default value (zero)

	/******************** SLICES ********************/
	fmt.Println("************* SLICES **************")
	var grades []int            //a slice of integers
	grades = append(grades, 30) //len=1 cap=??
	fmt.Println(grades)
	var grades2 = []int{18, 20, 30, 25} // len=4 cap=??
	fmt.Println(grades2)
	//lets use make()
	var grades3 = make([]int, 0, 4) //len=0 cap=4
	grades3 = append(grades3, 30)
	fmt.Println(grades3)
	fmt.Println("creating a slice from an array")
	arr3 := [5]int{1, 2, 3, 4, 5}
	slice := arr3[2:4]
	fmt.Println(slice)
	fmt.Println(len(slice))
	fmt.Println(cap(slice))

	/********************* MAPS *********************/
	fmt.Println("********** MAPS *********")
	//Dichiarare un dizionario così non crea errori, ma se provo ad aggiungere un nuovo elemento CRASHA!
	var dict map[string]string //nil map
	fmt.Println(dict)
	//dict["nome"] = "Leonidas"

	//la funzione 'make' è necessaria!
	dict2 := make(map[string]string) //normal map
	fmt.Println(dict2)
	dict2["cognome"] = "Disparta"
	//come dichiarare dei valori subito
	temperatures := map[string]int{
		"Roma":   17,
		"Parigi": 12,
		"Lima":   24, //notare l'ultima virgola
	}
	//cancellare un elemento
	delete(temperatures, "Parigi") //se do una chiave che non esiste (es. "parigi") non succede niente
	fmt.Println(temperatures)
	//using a key that does not exist:
	// If I don't capture the "ok", GOLANG crashes
	elem, ok := temperatures["London"]
	if ok {
		fmt.Println(elem)
	} else {
		fmt.Println("That city is not registered")
	}
	/********************* CUSTOM TYPES **********************/
	fmt.Println("************* CUSTOM TYPES ***************")
	type Age uint

	myAge := Age(30)
	fmt.Println(myAge)

	//Built‑in types that require make() or an inline assignment also require that the custom type follows the same rules
	type Phonebook map[string]string

	pb := make(Phonebook)
	pb["John Doe"] = "+393275621999"
	fmt.Println(pb)

	/************************** STRUCTS **************************/
	fmt.Println("**************** STRUCTS ***************")

	type PhonebookEntry struct {
		Address     string //notare che non ci sono virgole
		HomePhone   string
		MobilePhone string
	}

	type PhonebookExt map[string]PhonebookEntry

	pb2 := make(PhonebookExt)
	//oppure
	//var pb2 = PhonebookExt{}

	//add element
	pb2["John Doe"] = PhonebookEntry{ //qui invece servono le virgole
		Address:     "Via Nazionale 1",
		HomePhone:   "+3922211133333",
		MobilePhone: "+393278881111",
	}
	fmt.Println(pb2)
	// update an element
	// the next instruction would not work
	// pb2["John Doe"].Address = "Via del corso 101"
	// we need a temp variable to make changes
	entry := pb2["John Doe"]
	entry.Address = "Via del Corso 101"
	pb2["John Doe"] = entry
	fmt.Println(pb2)
	fmt.Println(pb2["John Doe"].Address) //notare come questo invece funziona senza problemi

	/******************* LOOPS *******************/
	fmt.Println("*************** LOOPS ****************")
	// c'è solo il loop FOR in golang
	arr4 := [4]int{1, 2, 3, 4}

	for index, value := range arr4 {
		fmt.Print(index)
		fmt.Print(" ")
		fmt.Println(value)
	}

	found := false
	i := 0
	for !found && i < len(arr4) {
		if arr4[i] == 2 {
			found = true
			fmt.Println("ho trovato il '2'")
		}
		i++
	}

	/*************** FUNCTIONS **************/
	fmt.Println("*************** FUNCTIONS **************")
	//anonymous functions
	var1 := func() {
		fmt.Println("Hello")
	}
	var1()
	//type function
	var printFn printFunction

	printFn = func(message string) bool {
		fmt.Println(message)
		return true
	}

	b := printFn("Hello world")
	fmt.Println(b)

	/*************** INTERFACES **************/
	fmt.Println("*************** INTERFACES **************")
	var s Shape
	s = Circle{Radius: 5}
	fmt.Println(s.Area())
	fmt.Println(s.Perimeter())

	s2 := Circle{Radius: 10}
	fmt.Println(s2.Area())
	fmt.Println(s2.Perimeter())

	/*************** ERRORS **************/
	fmt.Println("*************** ERRORS **************")
	//We do not import "error" because is a built-in type/interface, but we DO need the "errors" package
	var err error = errors.New("my custom error")
	fmt.Println(err)

}
