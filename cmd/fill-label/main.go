package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

const printerAddress = "x.x.x.x" // Replace with the actual printer address

// helper function to send generated ZPL to the printer
func sendToPrinter(address, zpl string) error {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	_, err = conn.Write([]byte(zpl))
	if err != nil {
		return fmt.Errorf("failed to send data to printer: %w", err)
	}

	return nil
}

func main() {

	labelDate := time.Now().Format("01 / 02 / 06")

	by := flag.String("by", "", "name or initials of the person who performed the fill")
	flag.Parse()
	if *by == "" {
		fmt.Println("Please provide the name or initials of the person who performed the fill using the -by flag.")
		flag.Usage()
		os.Exit(2)
	}

	// using ZPL to format label with date and "by" information
	zpl := fmt.Sprintf("^XA\n^FO50,50\n^A0N,50,50\n^FD%s BY %s^FS\n^XZ\n", labelDate, *by)
	if err := sendToPrinter(printerAddress, zpl); err != nil {
		fmt.Printf("Error sending to printer: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Label sent to printer successfully.")

	fmt.Print(zpl)
}
