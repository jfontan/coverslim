package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("I need source and destination")
		os.Exit(1)
	}

	c := NewCover()

	err := c.Load(os.Args[1])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	err = c.Save(os.Args[2])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
