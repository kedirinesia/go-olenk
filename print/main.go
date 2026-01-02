package main

import "fmt"

func main() {
	age := 19
	name := "pulung"
	fmt.Println("hello, my name is ", name, "im ", age, "years old")
	fmt.Printf("halo nama saya %v dan umur saya %v \n", name, age)
	fmt.Printf("halo nama saya %q dan umur saya %q \n", name, age)
	fmt.Printf("nama itu tipe datanya : %T \n", name)
	fmt.Printf("umur itu tipe datanya : %T", age)

}
