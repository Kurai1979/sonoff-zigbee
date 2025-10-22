package zigbee

import (
	"fmt"
	"sync"
	"time"
)

// Device represents a Zigbee device
type Device struct {
	ID         string
	Address    string
	LastSeen   time.Time
	RawData    []byte
	DeviceType string
}

// DeviceStore manages discovered Zigbee devices in memory
type DeviceStore struct {
	devices map[string]*Device
	mu      sync.RWMutex
	onFound func(*Device)
}

// NewDeviceStore creates a new device store
func NewDeviceStore() *DeviceStore {
	return &DeviceStore{
		devices: make(map[string]*Device),
	}
}

// SetOnFoundCallback sets a callback to be called when a new device is found
func (ds *DeviceStore) SetOnFoundCallback(callback func(*Device)) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.onFound = callback
}

// AddOrUpdateDevice adds or updates a device in the store
func (ds *DeviceStore) AddOrUpdateDevice(device *Device) bool {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	isNew := false
	if _, exists := ds.devices[device.ID]; !exists {
		isNew = true
	}

	ds.devices[device.ID] = device

	if isNew && ds.onFound != nil {
		ds.onFound(device)
	}

	return isNew
}

// GetDevice retrieves a device by ID
func (ds *DeviceStore) GetDevice(id string) (*Device, bool) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	device, exists := ds.devices[id]
	return device, exists
}

// GetAllDevices returns all stored devices
func (ds *DeviceStore) GetAllDevices() []*Device {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	devices := make([]*Device, 0, len(ds.devices))
	for _, device := range ds.devices {
		devices = append(devices, device)
	}
	return devices
}

// Count returns the number of devices in the store
func (ds *DeviceStore) Count() int {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return len(ds.devices)
}

// PrintDevice prints device information to console
func PrintDevice(device *Device) {
	fmt.Printf("\n=== New Zigbee Device Found ===\n")
	fmt.Printf("Device ID: %s\n", device.ID)
	fmt.Printf("Address: %s\n", device.Address)
	fmt.Printf("Type: %s\n", device.DeviceType)
	fmt.Printf("Last Seen: %s\n", device.LastSeen.Format(time.RFC3339))
	fmt.Printf("Raw Data: %x\n", device.RawData)
	fmt.Printf("==============================\n\n")
}
