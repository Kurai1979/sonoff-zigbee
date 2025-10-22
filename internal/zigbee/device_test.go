package zigbee

import (
	"testing"
	"time"
)

func TestDeviceStore(t *testing.T) {
	store := NewDeviceStore()

	// Test adding a new device
	device := &Device{
		ID:         "test_device_1",
		Address:    "00:11:22:33:44:55:66:77",
		LastSeen:   time.Now(),
		RawData:    []byte{0x01, 0x02, 0x03},
		DeviceType: "Router",
	}

	isNew := store.AddOrUpdateDevice(device)
	if !isNew {
		t.Error("Expected device to be new")
	}

	// Test count
	if store.Count() != 1 {
		t.Errorf("Expected count to be 1, got %d", store.Count())
	}

	// Test getting device
	retrieved, exists := store.GetDevice("test_device_1")
	if !exists {
		t.Error("Expected device to exist")
	}
	if retrieved.ID != device.ID {
		t.Errorf("Expected device ID %s, got %s", device.ID, retrieved.ID)
	}

	// Test updating existing device
	device.LastSeen = time.Now()
	isNew = store.AddOrUpdateDevice(device)
	if isNew {
		t.Error("Expected device to not be new on update")
	}

	// Test count after update
	if store.Count() != 1 {
		t.Errorf("Expected count to still be 1, got %d", store.Count())
	}
}

func TestGetAllDevices(t *testing.T) {
	store := NewDeviceStore()

	// Add multiple devices
	for i := 0; i < 3; i++ {
		device := &Device{
			ID:         string(rune('A' + i)),
			Address:    "00:00:00:00:00:00:00:00",
			LastSeen:   time.Now(),
			RawData:    []byte{byte(i)},
			DeviceType: "End Device",
		}
		store.AddOrUpdateDevice(device)
	}

	devices := store.GetAllDevices()
	if len(devices) != 3 {
		t.Errorf("Expected 3 devices, got %d", len(devices))
	}
}

func TestOnFoundCallback(t *testing.T) {
	store := NewDeviceStore()
	callbackCalled := false

	store.SetOnFoundCallback(func(d *Device) {
		callbackCalled = true
	})

	device := &Device{
		ID:         "callback_test",
		Address:    "00:00:00:00:00:00:00:00",
		LastSeen:   time.Now(),
		RawData:    []byte{0x01},
		DeviceType: "Sensor/Actuator",
	}

	store.AddOrUpdateDevice(device)

	if !callbackCalled {
		t.Error("Expected callback to be called for new device")
	}
}

func TestParseZigbeeMessage(t *testing.T) {
	// Test with valid data
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}
	device := parseZigbeeMessage(data)

	if device == nil {
		t.Fatal("Expected device to be parsed")
	}

	if device.ID == "" {
		t.Error("Expected device ID to be set")
	}

	if device.Address == "" {
		t.Error("Expected device address to be set")
	}

	if len(device.RawData) != len(data) {
		t.Errorf("Expected raw data length %d, got %d", len(data), len(device.RawData))
	}

	// Test with insufficient data
	shortData := []byte{0x01, 0x02}
	device = parseZigbeeMessage(shortData)
	if device != nil {
		t.Error("Expected nil device for insufficient data")
	}
}

func TestDeviceTypes(t *testing.T) {
	tests := []struct {
		data         []byte
		expectedType string
	}{
		{[]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}, "Coordinator"},
		{[]byte{0x02, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}, "Router"},
		{[]byte{0x03, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}, "End Device"},
		{[]byte{0x04, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}, "Sensor/Actuator"},
		{[]byte{0x01, 0x02, 0x03, 0x04}, "Unknown"}, // Less than 9 bytes
	}

	for _, tt := range tests {
		device := parseZigbeeMessage(tt.data)
		if device != nil && device.DeviceType != tt.expectedType {
			t.Errorf("Expected device type %s for data %x, got %s",
				tt.expectedType, tt.data, device.DeviceType)
		}
	}
}
