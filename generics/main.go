package main

import (
	"cmp"
	"fmt"
)

func main() {
	v1 := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b2 := []float32{1.2, 2.4, 3.6, 4.2, 5.7, 6.4, 7.5, 8.2, 9.6, 10.3}
	fmt.Println("v1: ", Sum01(v1))
	fmt.Println("v2: ", Sum01(b2))
	fmt.Println("v1: ", Sum02(v1))
	fmt.Println("v2: ", Sum02(b2))
	anyType(2, 223)                    // Si declaro un sólo genérico entonces tienen que ser del mismo tipo
	anyTypeTwo[int, string](4, "Hola") // Si declaro mas de un genérico entonces pueden ser de distintos tipos
	anyTypeTwo(4.4, "Juan Valdez")

	//La palabra reservada "comparable" me permite comparar valores
	comparableType(2, 3)
	comparableType(4.4, 4.4)
	comparableType("Juan", "Juan")
	orderedValues(2, 3)

	csINT := customSlice[int]{2, 2, 2, 4, 4, 6, 45, 78, 56, 765, 567, 678}
	csSTRING := customSlice[string]{"Juan", "Maria", "Pedro", "Ana", "Luis", "Maria"}
	fmt.Println(csINT)
	fmt.Println(csSTRING)

	fd := myGenericData[MyFirstData]{
		StringData: "Matias Piccato",
		Data:       MyFirstData{}}

	sd := myGenericData[MySecondData]{
		StringData: "Maria",
		Data:       MySecondData{}}

	fmt.Println(fd)
	fmt.Println(sd)
	fd.Data.ImprimirPrimero()
	sd.Data.ImprimirSegundo()

}

func Sum01[N int | int64 | int32 | float32 | float64](v []N) N {
	var s N

	for _, i := range v {
		s += i
	}

	return s
}

// Genero interfaces

type Number interface {
	int | int64 | int32 | float32 | float64
}

func Sum02[N Number](v []N) N {
	var s N

	for _, i := range v {
		s += i
	}

	return s
}

func anyType[N any](n1, n2 N) {
	fmt.Println(n1, n2)
}

func anyTypeTwo[N1 any, N2 any](n1 N1, n2 N2) {
	fmt.Println(n1, n2)
}

func comparableType[N comparable](n1, n2 N) {
	fmt.Println(n1, " y ", n2, "Son iguales: ", n1 == n2)
}

func orderedValues[N cmp.Ordered](v1, v2 N) {
	fmt.Println(v1, " y ", v2, "Son iguales: ", v1 == v2)
	fmt.Println(v1, " y ", v2, "Son diferentes: ", v1 != v2)
	fmt.Println(v1, " y ", v2, "Son mayores: ", v1 > v2)
	fmt.Println(v1, " y ", v2, "Son menores: ", v1 < v2)
	fmt.Println(v1, " y ", v2, "Son mayores o iguales: ", v1 >= v2)
	fmt.Println(v1, " y ", v2, "Son menores o iguales: ", v1 <= v2)
}

type customSlice[P int | string] []P

type (
	myGenericData[D any] struct {
		StringData string
		Data       D
	}

	MyFirstData  struct{}
	MySecondData struct{}
)

func (v MyFirstData) ImprimirPrimero() {
	fmt.Println("Primera Estructura")
}

func (v MySecondData) ImprimirSegundo() {
	fmt.Println("Segunda Estructura")
}
