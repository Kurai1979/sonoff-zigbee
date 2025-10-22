package main

import (
	"fmt"
	"time"

	"github.com/Kurai1979/sonoff-zigbee/internal/zigbee"
)

func main() {
	// Create a device store for demonstration
	store := zigbee.NewDeviceStore()

	// Set callback to print devices when found
	store.SetOnFoundCallback(zigbee.PrintDevice)

	fmt.Println("=== Zigbee Device Discovery Demo ===")
	fmt.Println("Simulating device discovery...")
	fmt.Println()

	// Simulate discovering devices
	simulatedDevices := [][]byte{
		{0x01, 0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xFF}, // Coordinator
		{0x02, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF, 0x11, 0x22}, // Router
		{0x03, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}, // End Device
		{0x04, 0xFF, 0xEE, 0xDD, 0xCC, 0xBB, 0xAA, 0x99, 0x88}, // Sensor/Actuator
	}

	for i, data := range simulatedDevices {
		time.Sleep(500 * time.Millisecond)
		fmt.Printf("Received message %d: %x\n", i+1, data)
		
		// Parse the message (this would normally happen in ReadFromDongle)
		device := &zigbee.Device{
			ID:         fmt.Sprintf("zigbee_%02x%02x%02x%02x", data[0], data[1], data[2], data[3]),
			Address:    fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x:%02x:%02x", 
				data[0], data[1], data[2], data[3], data[4], data[5], data[6], data[7]),
			LastSeen:   time.Now(),
			RawData:    data,
			DeviceType: getDeviceType(data[0]),
		}
		
		isNew := store.AddOrUpdateDevice(device)
		if !isNew {
			fmt.Printf("Updated existing device: %s\n", device.ID)
		}
		fmt.Printf("Total devices discovered: %d\n\n", store.Count())
	}

	// Test updating an existing device
	fmt.Println("=== Simulating device update ===")
	time.Sleep(500 * time.Millisecond)
	updateData := simulatedDevices[0] // Same as first device
	device := &zigbee.Device{
		ID:         fmt.Sprintf("zigbee_%02x%02x%02x%02x", updateData[0], updateData[1], updateData[2], updateData[3]),
		Address:    fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x:%02x:%02x", 
			updateData[0], updateData[1], updateData[2], updateData[3], updateData[4], updateData[5], updateData[6], updateData[7]),
		LastSeen:   time.Now(),
		RawData:    updateData,
		DeviceType: getDeviceType(updateData[0]),
	}
	
	isNew := store.AddOrUpdateDevice(device)
	if !isNew {
		fmt.Printf("Updated existing device: %s\n", device.ID)
	}
	fmt.Printf("Total devices discovered: %d\n\n", store.Count())

	// Display all discovered devices
	fmt.Println("=== All Discovered Devices ===")
	devices := store.GetAllDevices()
	for i, d := range devices {
		fmt.Printf("%d. ID: %s, Type: %s, Address: %s\n", 
			i+1, d.ID, d.DeviceType, d.Address)
	}
	
	fmt.Printf("\nDemo complete. Total devices in memory: %d\n", store.Count())
}

func getDeviceType(firstByte byte) string {
	switch firstByte {
	case 0x01:
		return "Coordinator"
	case 0x02:
		return "Router"
	case 0x03:
		return "End Device"
	default:
		return "Sensor/Actuator"
	}
}
