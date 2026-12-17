package main

import (
	"fmt"
	"sync"
)

type Person struct {
    Name string
    Age  int
}

func main() {
    var pool = sync.Pool{
        New: func() any {
            fmt.Println("Creating new Person")
            return &Person{}
        },
    }

    var wg sync.WaitGroup

    for i := 0; i < 10; i++ {
        wg.Add(1)

        go func(id int) {
            defer wg.Done()

            person := pool.Get().(*Person)

            // Reset before reuse
            *person = Person{}

            person.Name = fmt.Sprintf("Person-%d", id)
            person.Age = 20 + id

            fmt.Println(person.Name, person.Age)

            // Reset before returning to the pool
            *person = Person{}
            pool.Put(person)
        }(i)
    }

    wg.Wait()
}


// type Person struct {
// 	name string
// 	age  int
// }

// func main() {
// 	// pool is a concurrency primitive that allows you to manage a set of reusable resources, such as goroutines or database connections. It helps to limit the number of concurrent operations and can improve performance by reusing resources instead of creating new ones for each operation.
// 	// the primary purpose of pool is to reduce the overhead of creating and destroying resources, which can be expensive in terms of time and memory. By reusing resources, you can improve the efficiency of your application and reduce the risk of resource exhaustion.
// 	var personPool = sync.Pool{
// 		New: func() any {
// 			return &Person{}
// 		},// the New function is called when a new resource is needed and the pool is empty. It creates a new instance of the resource and returns it to the caller. Or just being simple: if the pool doesn't have an available object, create a new one
// 	}

// 	person1 := personPool.Get().(*Person)// this is type assertion, it asserts that the value returned by personPool.Get() is of type *Person. If the assertion fails, it will panic. The Get method retrieves an object from the pool. If the pool is empty, it will call the New function to create a new object.
// 	person1.name = "Alice"
// 	person1.age = 30
// 	fmt.Println("Got person: ", person1)
// 	fmt.Printf("Person 1 - Name: %s, Age: %d\n", person1.name, person1.age)

// 	personPool.Put(person1)// put method returns an object to the pool, making it available for reuse. This helps to reduce the overhead of creating new objects and can improve performance in applications that require frequent object creation and destruction. However, GC is allowed to reclaim the memory of the object if it is no longer needed, so you should not rely on the pool to keep objects alive indefinitely.
// 	fmt.Println("Returned person to pool")

// 	person2 := personPool.Get().(*Person)
// 	fmt.Println("Got person 2: ", person2)

// 	person3 := personPool.Get().(*Person)
// 	fmt.Println("Got person 3: ", person3)

// 	personPool.Put(person2)
// 	personPool.Put(person3)
// 	fmt.Println("Returned persons to pool")

// 	person4 := personPool.Get().(*Person)
// 	fmt.Println("Got person 4: ", person4)

// 	person5 := personPool.Get().(*Person)
// 	fmt.Println("Got person 5: ", person5)

// 	fmt.Println(&personPool)
// }

