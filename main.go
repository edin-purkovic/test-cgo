package main

// #include "hello.c"
import "C"

func main() {
	// let's call it
	C.hello()
}
