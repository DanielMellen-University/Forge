package main

import "fmt"

func greeting() string {
	return "hello from forge " + version
}

func main() {
	fmt.Println(greeting())
}
