package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	serial := flag.String("serial", "", "serial number")
	flag.Parse()

	if *serial == "" {
		fmt.Println("Error: Serial number is required.")
		flag.Usage()
		os.Exit(2)
	}

	fmt.Printf("Serial number provided: %s\n", *serial)
}
