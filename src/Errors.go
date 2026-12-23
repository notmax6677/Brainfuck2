package src

// error messages
var errors = map[string]string{
	"wrong_file_extension": "Wrong file type: scripts must end in .bf2",

	"last_char_of_script": "The last command must end with ;",

	"first_char_of_command": "Commands must start with !, \", + or -",

	"wrong_binary_input": "Characters need exactly 8 binary digits, like !01001000;",

	"no_number_splitter": "Sums need a % between the two numbers, like +10%5;",

	"script_empty": "This script is empty",
}
