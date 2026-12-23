package src

import (
	"fmt"
	"os"
	"strconv"
)

// tries to run the given string as an integer, which will be outputted as binary code
func runInteger(integer string) {
	// try to convert the integer to a string
	number, err := strconv.Atoi(integer)

	// if error is anything other than nil
	if err != nil {
		fmt.Print("\nThat isn't a whole number.\n\n")

		os.Exit(1)
	}

	// turn the number into an integer
	intNumber := int(number)

	// print the integer in binary form
	fmt.Print(strconv.FormatInt(int64(intNumber), 2))
	//fmt.Println(intNumber)
}
