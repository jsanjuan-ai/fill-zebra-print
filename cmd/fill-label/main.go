package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {

	labelDate := time.Now().Format("01 / 02 / 06")

	by := flag.String("by", "", "name or initials of the person who performed the fill")
	flag.Parse()
	if *by == "" {
		fmt.Println("Please provide the name or initials of the person who performed the fill using the -by flag.")
		flag.Usage()
		os.Exit(2)
	}

	zpl := fmt.Sprintf("^XA\n^FO50,50\n^A0N,50,50\n^FD%s BY %s^FS\n^XZ\n", labelDate, *by)
	fmt.Print(zpl)
}
