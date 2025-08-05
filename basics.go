/* Hello world in Go */
package main

import (
	"fmt"
	
)

func main() {
   fmt.Println("Hello, World!")
   main1()
   main2()
   main3()
   main4()
   main5()
   main6()
   main7()
   main8()
   main9()

}

/* 
 Go variable Types
 - int, float64, string, bool

 declare variables using:
 - var name type
 - name := value (type inference)
 - constants using const keyword

 */



func main1() {
	// Variable declaration
	var name string = "Manoj"
	var age int = 21

	// Type inference
	city := "Bangalore"

	// Constant
	const pi = 3.14

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("City:", city)
	fmt.Println("Pi:", pi)
}


func main2() {
	// Go multiple Varabile declaration

	a,b,c,d := 1, 2, 3, 4
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)	
	fmt.Println(d)
}

/* 
Constants in Go 
Two types
- Types constants - these are declared with a specific type
- Untypes constants - these are declared without a type 
They can be used in expressions and can be assigned to variables of any type.
They are useful for defining values that should not change throughout the program.
*/


/* 
The Printf() Function
The Printf() function first formats its argument based on the given formatting verb and then prints them.

Here we will use two formatting verbs:

%v is used to print the value of the arguments
%T is used to print the type of the arguments
*/

/* Gp general Formatting verbs
%v	Prints the value in the default format
%#v	Prints the value in Go-syntax format
%T	Prints the type of the value
%%	Prints the % sign
*/

func main3() {
	i := 42 
	txt := "Hello, World!"

	fmt.Printf("%v\n",i)
	fmt.Printf("%T\n",i)
	fmt.Printf("%#v\n",i)
	fmt.Printf("%v%%\n", i)
	fmt.Printf("%v\n",txt)
	fmt.Printf("%T\n",txt)
	fmt.Printf("%#v\n",txt)


}

/* Formatting verbs for integers
%b	Base 2
%d	Base 10
%+d	Base 10 and always show sign
%o	Base 8
%O	Base 8, with leading 0o
%x	Base 16, lowercase
%X	Base 16, uppercase
%#x	Base 16, with leading 0x
%4d	Pad with spaces (width 4, right justified)
%-4d	Pad with spaces (width 4, left justified)
%04d	Pad with zeroes (width 4
*/

func main4() {
  var i = 15
 
  fmt.Printf("%b\n", i)
  fmt.Printf("%d\n", i)
  fmt.Printf("%+d\n", i)
  fmt.Printf("%o\n", i)
  fmt.Printf("%O\n", i)
  fmt.Printf("%x\n", i)
  fmt.Printf("%X\n", i)
  fmt.Printf("%#x\n", i)
  fmt.Printf("%4d\n", i)
  fmt.Printf("%-4d\n", i)
  fmt.Printf("%04d\n", i)
}

/* Go boolean Data type */

func main5() {
	var b1 bool = true
	var b2 bool = false
	var b3 bool
	b4 := true

	fmt.Println("b1:", b1)
	fmt.Println("b2:", b2)
	fmt.Println("b3:", b3)
	fmt.Println("b4:", b4)
	fmt.Printf("Type of b1: %T\n", b1)
	fmt.Printf("Type of b2: %T\n", b2)

}

// Go Arrays

func main6() {
	var arr= [5]int{1,2,4,5,6,} // fully intialized
	var arr1=[3]int{} //not intialized
	var arr3=[4]int{1,2,4}
	text :=[4]string{"volvo","BMW","Audi","Mercides"}

	fmt.Println(arr1,arr3)
	fmt.Println("the the cars are:", text)

	fmt.Println(arr[0],arr[4])
	fmt.Println(text[2])

	text[2]="audi 2"
	fmt.Println(text)

	arr5 :=[4]int{1:10}
	fmt.Println(arr5)
	fmt.Println(len(text))
	fmt.Println(len(arr1))
}

/*
Go Slices
lices are similar to arrays, but are more powerful and flexible
Like arrays, slices are also used to store multiple values of the same type in a single variable.
However, unlike arrays, the length of a slice can grow and shrink as you see fit.
In Go, there are several ways to create a slice:

Using the []datatype{values} format
Create a slice from an array
Using the make() function

In Go, there are two functions that can be used to return the length and capacity of a slice:

len() function - returns the length of the slice (the number of elements in the slice)
cap() function - returns the capacity of the slice (the number of elements the slice can grow or shrink to)

*/

func main7() {
  myslice1 := []int{}
  fmt.Println(len(myslice1))
  fmt.Println(cap(myslice1))
  fmt.Println(myslice1)

  myslice2 := []string{"Go", "Slices", "Are", "Powerful"}
  fmt.Println(len(myslice2))
  fmt.Println(cap(myslice2))
  fmt.Println(myslice2)
}

func main8() {
	myslice1 := make([]int, 5, 10)
	fmt.Printf("myslice = %v\n", myslice1)
	fmt.Printf("length=%d/n", len(myslice1))
	fmt.Printf("capacity=%d/n", cap(myslice1))

}

//modify slice
func main9() {
// Append elements to a slice
  myslice1 := []int{1, 2, 3, 4, 5, 6}
  fmt.Printf("myslice1 = %v\n", myslice1)
  fmt.Printf("length = %d\n", len(myslice1))
  fmt.Printf("capacity = %d\n", cap(myslice1))

  myslice1 = append(myslice1, 20, 21)
  fmt.Printf("myslice1 = %v\n", myslice1)
  fmt.Printf("length = %d\n", len(myslice1))
  fmt.Printf("capacity = %d\n", cap(myslice1))

// create a new slice an dappend it to an existing slice
  myslice4 := []int{1,2,3}
  myslice2 := []int{4,5,6}
  myslice3 := append(myslice4, myslice2...)

  fmt.Printf("myslice3=%v\n", myslice3)
  fmt.Printf("length=%d\n", len(myslice3))
  fmt.Printf("capacity=%d\n", cap(myslice3))

  numbers :=[]int{1,2,3,4,5,6,7,8,9,10,11,12,13,14,15}

  fmt.Printf("numbers = %v\n", numbers)
  fmt.Printf("length = %d\n", len(numbers))
  fmt.Printf("capacity = %d\n", cap(numbers))

  // create copy with only needed elements
  needednumbers := numbers[: len(numbers)-10]
  numberscopy :=make([]int,len(needednumbers))
  copy(numberscopy, needednumbers)

	fmt.Printf("numbersCopy = %v\n", numberscopy)
  fmt.Printf("length = %d\n", len(numberscopy))
  fmt.Printf("capacity = %d\n", cap(numberscopy))	

}



