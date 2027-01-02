package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/nx-xn2002/monkey-language/repl"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Hello %s, this is the Monkey language\n", user.Username)
	fmt.Printf("Feel free to type.\n")
	repl.Start(os.Stdin, os.Stdout)
}
