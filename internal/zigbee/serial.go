package zigbee

import (
	"log"
	"time"

	"github.com/tarm/serial"
)

func ReadFromDongle(portname string, baudRate int) {
	config := &serial.Config{Name: portname, Baud: baudRate, ReadTimeout: time.Second * 5}
	s, err := serial.OpenPort(config)
	if err != nil {
		log.Fatalf("failed to open serial port: %v", err)
	}
	defer func() {
		err := s.Close()
		if err != nil {
			log.Printf("error closing serial port: %v", err)
		}
	}()

	buf := make([]byte, 128)
	for {
		n, err := s.Read(buf)
		if err != nil {
			log.Printf("error reading from serial port: %v", err)
			break
		}
		if n > 0 {
			log.Printf("Received: %x", buf[:n])
		}
	}
}
