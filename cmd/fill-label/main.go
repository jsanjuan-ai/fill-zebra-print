package main

import (
	"fmt"
	"time"
)

func main() {

	labelDate := time.Now().Format("01 / 02 / 06")
	zpl := fmt.Sprintf("^XA\n^FO50,50\n^A0N,50,50\n^FD%s^FS\n^XZ\n", labelDate)
	fmt.Print(zpl)
}
