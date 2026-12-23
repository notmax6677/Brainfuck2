package src

import (
	"fmt"
	"io/ioutil"
	"os"
)

// loads the script and returns a string containing the contents of the script
func loadScript(script string) string {
	// read the file
	content, err := ioutil.ReadFile(script)

	// if error is equal to something other than nil
	if err != nil {
		fmt.Println("Couldn't open that file.")
		os.Exit(1)
	}

	// return stringified version of content
	return string(content)
}
