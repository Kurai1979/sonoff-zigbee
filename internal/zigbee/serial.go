package zigbee

import (
	"fmt"
	"log"
	"time"

	"github.com/tarm/serial"
)

func ReadFromDongle(portname string, baudRate int) {
	// Create device store
	store := NewDeviceStore()

	// Set callback to print devices when found
	store.SetOnFoundCallback(PrintDevice)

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

	log.Printf("Scanning for Zigbee devices on %s...\n", portname)

	buf := make([]byte, 128)
	for {
		n, err := s.Read(buf)
		if err != nil {
			log.Printf("error reading from serial port: %v", err)
			break
		}
		if n > 0 {
			log.Printf("Received: %x", buf[:n])

			// Parse and store device
			device := parseZigbeeMessage(buf[:n])
			if device != nil {
				isNew := store.AddOrUpdateDevice(device)
				if !isNew {
					log.Printf("Updated existing device: %s\n", device.ID)
				}
				log.Printf("Total devices discovered: %d\n", store.Count())
			}
		}
	}
}

// parseZigbeeMessage parses raw Zigbee data and creates a Device
// This is a simplified parser - in a real implementation, you would decode
// the actual Zigbee protocol frames
func parseZigbeeMessage(data []byte) *Device {
	if len(data) < 4 {
		return nil
	}

	// Generate a device ID based on the message data
	// In a real implementation, this would extract the actual device address
	// from the Zigbee protocol frame
	deviceID := fmt.Sprintf("zigbee_%02x%02x%02x%02x", data[0], data[1], data[2], data[3])

	// Extract address (simplified - would be more complex in real Zigbee parsing)
	address := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x:%02x:%02x",
		data[0], data[1], data[2], data[3],
		data[min(4, len(data)-1)], data[min(5, len(data)-1)],
		data[min(6, len(data)-1)], data[min(7, len(data)-1)])

	// Determine device type based on message patterns
	deviceType := "Unknown"
	if len(data) > 8 {
		switch {
		case data[0] == 0x01:
			deviceType = "Coordinator"
		case data[0] == 0x02:
			deviceType = "Router"
		case data[0] == 0x03:
			deviceType = "End Device"
		default:
			deviceType = "Sensor/Actuator"
		}
	}

	return &Device{
		ID:         deviceID,
		Address:    address,
		LastSeen:   time.Now(),
		RawData:    append([]byte(nil), data...), // Copy data
		DeviceType: deviceType,
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
