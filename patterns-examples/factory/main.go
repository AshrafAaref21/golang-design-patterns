package main

import (
	"factoryapp/products"
	"fmt"
)

func main() {
	factory := products.Product{}
	newProduct := factory.New()

	fmt.Println("My Product was created at", newProduct.CreatedAt.UTC())
}
