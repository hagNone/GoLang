/* Hello world in Go */
package main

import (
	"fmt"
	
)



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

//Go operators

//operators are used to perform operations on varaibles and values
//Go has the following types of operators:
//Arithmetic operators
//Logical operators
//Bitwise operators
//Assignment operators
//comprsion operators

func Arithoperators(x int, y int){
	fmt.Println("Addition:", x + y)
	fmt.Println("Subtraction:", x - y)
	fmt.Println("Multiplication:", x * y)
	fmt.Println("Division:", x / y)
	fmt.Println("Modulus:", x % y)
	fmt.Println("Exponentiation:", x ^ y) // Go does not have an exponentiation operator
	fmt.Println("Increment:", x + 1)
	fmt.Println("Decrement:", x - 1)
	fmt.Println("Negation:", -x)

}


func Assignmentoper(x int) {
	x = 5
	fmt.Println("Assignment:", x)

	x += 5
	fmt.Println("Addition Assignment:", x)

	x -= 5
	fmt.Println("Subtraction Assignment:", x)

	x *= 5
	fmt.Println("Multiplication Assignment:", x)

	x /= 5
	fmt.Println("Division Assignment:", x)

	x %= 5
	fmt.Println("Modulus Assignment:", x)

	x &= 5
	fmt.Println("Bitwise AND Assignment:", x)

	x |= 5
	fmt.Println("Bitwise OR Assignment:", x)

	x ^= 5
	fmt.Println("Bitwise XOR Assignment:", x)

	x <<= 1
	fmt.Println("Bitwise Left Shift Assignment:", x)

	x >>= 1
	fmt.Println("Bitwise Right Shift Assignment:", x)
}

// Go comparison operators
// Comparison operators are used to compare two values.
// They return a boolean value (true or false) based on the comparison.

func comparisonOperators(x int, y int) {
	fmt.Println("Equal:", x == y)
	fmt.Println("Not Equal:", x != y)
	fmt.Println("Greater Than:", x > y)
	fmt.Println("Less Than:", x < y)
	fmt.Println("Greater Than or Equal To:", x >= y)
	fmt.Println("Less Than or Equal To:", x <= y)
}

// Logical operators

func logicalOperators(a bool, b bool) {
	fmt.Println("Logical AND:", a && b)
	fmt.Println("Logical OR:", a || b)
	fmt.Println("Logical NOT:", !a)
}

func Bitwiseoper(x int, y int) {
	fmt.Println("Bitwise AND:", x & y)
	fmt.Println("Bitwise OR:", x | y)
	fmt.Println("Bitwise XOR:", x ^ y)
	fmt.Println("Bitwise Left Shift:", x << 1)
	fmt.Println("Bitwise Right Shift:", x >> 1)
}

// Go conditions
/*
Use if to specify a block of code to be executed, if a specified condition is true
Use else to specify a block of code to be executed, if the same condition is false
Use else if to specify a new condition to test, if the first condition is false
Use switch to specify many alternative blocks of code to be executed
*/

func condtion() {
	if true {
		fmt.Println("This is true")
	} else {
		fmt.Println("This is false")
	}

	if x := 10; x > 5 {
		fmt.Println("x is greater than 5")
	} else {
		fmt.Println("x is less than or equal to 5")
	}

	switch x := 10; x {
	case 1:
		fmt.Println("x is 1")
	case 2:
		fmt.Println("x is 2")
	default:
		fmt.Println("x is neither 1 nor 2")
	}
	var x, y, z int = 10, 20, 30
	if  (x>y) && (y>z){
		fmt.Println("x is greater than y and y is greater than z")
	} else {
		fmt.Println("Condition not met")
	}

}

// Go for loops
/*The for loop is the only loop in Go.
It can be used to iterate over a range of values, such as an array, slice, or map.
There are three forms of the for loop in Go:
1. The traditional for loop, which consists of an initialization statement, a condition, and an increment statement.
2. The for range loop, which is used to iterate over a range of values.
3. The for loop with a condition, which is used to execute a block of code while a condition is true.
*/
func forLoopExample() {
	for i := 0; i < 5; i++ {
		fmt.Println("Iteration:", i)
	}

	arr := []int{1, 2, 3, 4, 5}
	for i, value := range arr {
		fmt.Printf("Index: %d, Value: %d\n", i, value)
	}

	i := 0
	for i < 5 {
		fmt.Println("While Loop Iteration:", i)
		i++
	}
}

/*
Naming Rules for Go Functions
A function name must start with a letter
A function name can only contain alpha-numeric characters and underscores (A-z, 0-9, and _ )
Function names are case-sensitive
A function name cannot contain spaces
If the function name consists of multiple words, techniques introduced 
for multi-word variable naming can be used
*/

/*
Function With Parameter Example
The following example has a function with one parameter (fname) of type string. 
When the familyName() function is called, we also pass along a name (e.g. Liam),
and the name is used inside the function, which outputs several different first names, 
but an equal last name:
*/

func myFunction(x int, y int) int {
  return x + y
}

// Go recuusrion Function
/* Go accepts recursion functions. A function is recursive if it
 calls itself and reaches a stop condition.
In the following example, testcount() is a function that calls itself. 
We use the x variable as the data, which increments with 1 (x + 1) every time we recurse.
The recursion ends when the x variable equals to 11 (x == 11). 
Recursion is a common mathematical and programming concept.
This has the benefit of meaning that you can loop through 
data to reach a result.
The developer should be careful with recursion functions as it can be 
quite easy to slip into writing a function which never terminates, 
or one that uses excess amounts of memory or processor power. 
However, when written correctly recursion can be a very efficient and 
mathematically-elegant approach to programming.

In the following example, factorial_recursion() 
is a function that calls itself. We use the x variable as the data, 
which decrements (-1) every time we recurse. The recursion ends when 
the condition is not greater than 0 (i.e. when it is 0).*/

func recuusrion_function(x float64) (y float64) {
	if x>0{
		y=x*recuusrion_function(x-1)

	}else{
		y=1
	}
	return
}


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
   Arithoperators(10, 5)
   Assignmentoper(10)
   comparisonOperators(10, 5)
   logicalOperators(true, false)
   Bitwiseoper(10, 5)
   condtion()
   forLoopExample()
   fmt.Println(myFunction(5,6))
   fmt.Println(recuusrion_function(4))


}