package src

import "fmt"

// help message (not that helpful)
func Help() {
	fmt.Println("Usage: bf2 script.bf2")
	fmt.Println("")
	fmt.Println("!01001000;   print a character (add l for lowercase)")
	fmt.Println("!-;          print a space")
	fmt.Println("\"100;        print a number in binary")
	fmt.Println("+10%5;       add")
	fmt.Println("-10%8;       subtract")
}
