package main

import "fmt"

type Animal interface {
	Says()
	LikesWater() bool
}

type Dog struct{}

func (d *Dog) Says() {
	fmt.Println("Woof")
}

func (d *Dog) LikesWater() bool {
	return true
}

type Cat struct{}

func (c *Cat) Says() {
	fmt.Println("Meow")
}

func (c *Cat) LikesWater() bool {
	return false
}

type AnimalFactory interface {
	CreateAnimal() Animal
}

type DogFactory struct{}

func (df *DogFactory) CreateAnimal() Animal {
	return &Dog{}
}

type CatFactory struct{}

func (cf *CatFactory) CreateAnimal() Animal {
	return &Cat{}
}

func main() {

	dogFactory := &DogFactory{}
	catFactory := &CatFactory{}

	dog := dogFactory.CreateAnimal()
	cat := catFactory.CreateAnimal()

	dog.Says()
	fmt.Println("Dog likes water:", dog.LikesWater())

	cat.Says()
	fmt.Println("Cat likes water:", cat.LikesWater())

}
