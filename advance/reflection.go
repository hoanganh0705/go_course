package main

import (
	"fmt"
	"reflect"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	p := Person{Name: "John", Age: 30}
	v := reflect.ValueOf(p)
	fmt.Println("Type:", v)

	for i := range v.NumField() {
		fmt.Printf("Field %d: %v\n", i, v.Field(i))
	}

	v1 := reflect.ValueOf(&p).Elem()
	fmt.Println(v1)

	nameField := v1.FieldByName("Name")
	if nameField.IsValid() && nameField.CanSet() {
		nameField.SetString("Jane")
	}

	fmt.Println("Updated Person:", p)
}

// func main() {
// 	// reflection is a mechanism that allows a program to inspect and manipulate its own structure and behavior at runtime. It is commonly used in programming languages like Go, Java, and Python to achieve dynamic behavior and introspection.

// when you use reflect.valueof you can only read the value of the variable but you cannot modify it. If you want to modify the value of a variable using reflection, you need to use reflect.valueof with a pointer to the variable and then call the elem method to get the underlying value that can be modified.

// 	v := 24
// 	x := reflect.ValueOf(v)
// 	t := reflect.TypeOf(v)

// 	fmt.Println("Value: ", v)
// 	fmt.Println("Type: ", t)
// 	fmt.Println("Kind: ", x.Kind())
// 	fmt.Println("Is integer: ", x.Kind() == reflect.Int)
// 	fmt.Println("Is float: ", x.Kind() == reflect.Float64)
// 	fmt.Println	("Is string: ", x.Kind() == reflect.String)
// 	fmt.Println("Is zero: ", x.IsZero())

// 	y := reflect.ValueOf(&v).Elem()
// 	fmt.Println("Value: ", y.Interface())
// 	fmt.Println("Type: ", y.Type())
// 	fmt.Println("Kind: ", y.Kind())
// 	fmt.Println("Is integer: ", y.Kind() == reflect.Int)
// 	fmt.Println("Is float: ", y.Kind() == reflect.Float64)
// 	fmt.Println("Is string: ", y.Kind() == reflect.String)
// 	fmt.Println("Is zero: ", y.IsZero())

// 	var itf interface{} = "Hello"
// 	v3 := reflect.ValueOf(itf)

// 	fmt.Println("V3 type: ", v3.Type())
// 	if v3.Kind() == reflect.String {
// 		fmt.Println("V3 value: ", v3.String())
// 	}
// }