package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

type Config struct {
	PrinterAddress string `json:"printer_address"`
}

// helper function to load configuration from a JSON file
func loadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var config Config
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		return Config{}, fmt.Errorf("failed to decode config file: %w", err)
	}

	return config, nil
}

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
	configPath := flag.String("config", "zebra_config.json", "path to the configuration file")
	by := flag.String("by", "", "name or initials of the person who performed the fill")
	labelDate := time.Now().Format("01 / 02 / 06")
	flag.Parse()

	if *by == "" {
		fmt.Println("Please provide the name or initials of the person who performed the fill using the -by flag.")
		flag.Usage()
		os.Exit(2)
	}

	config, err := loadConfig(*configPath)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// using ZPL to format label with date and "by" information
	zpl := fmt.Sprintf("^XA\n^FO50,50\n^A0N,50,50\n^FD%s BY %s^FS\n^XZ\n", labelDate, *by)
	if err := sendToPrinter(config.PrinterAddress, zpl); err != nil {
		fmt.Printf("Error sending to printer: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Label sent to printer successfully.")
	fmt.Print(zpl)
}
