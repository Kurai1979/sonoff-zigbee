# Sonoff Zigbee Device Scanner

A Go application for discovering and managing Zigbee devices through a Sonoff Zigbee dongle.

## Features

- **Device Discovery**: Automatically detects Zigbee devices from serial communication
- **In-Memory Storage**: Stores discovered devices in memory with thread-safe operations
- **Real-time Console Output**: Prints device information to console when new devices are found
- **Device Management**: Tracks device updates and maintains device state

## Project Structure

```
.
├── cmd/
│   ├── demo/          # Demo application showcasing device discovery
│   └── zigbee-cli/    # Main CLI application for real Zigbee dongle
└── internal/
    └── zigbee/        # Core Zigbee functionality
        ├── device.go       # Device data structures and storage
        ├── device_test.go  # Comprehensive tests
        └── serial.go       # Serial communication and device parsing
```

## Usage

### With Real Hardware

To use with an actual Sonoff Zigbee dongle:

```bash
go run cmd/zigbee-cli/main.go
```

The application will:
1. Connect to the Zigbee dongle at `/dev/ttyUSB0` (115200 baud)
2. Listen for Zigbee messages
3. Parse and store discovered devices in memory
4. Print device information to console when found

### Demo Mode

To see the functionality without hardware:

```bash
go run cmd/demo/main.go
```

This demonstrates:
- Device discovery simulation
- Console output formatting
- Device storage and updates
- Summary of all discovered devices

## Device Information

Each discovered device includes:
- **Device ID**: Unique identifier derived from Zigbee address
- **Address**: MAC-style address (e.g., `01:12:34:56:78:9a:bc:de`)
- **Type**: Device type (Coordinator, Router, End Device, Sensor/Actuator)
- **Last Seen**: Timestamp of last communication
- **Raw Data**: Original message data for debugging

## Example Output

```
Scanning for Zigbee devices on /dev/ttyUSB0...
Received: 01123456789abcdeff

=== New Zigbee Device Found ===
Device ID: zigbee_01123456
Address: 01:12:34:56:78:9a:bc:de
Type: Coordinator
Last Seen: 2025-10-22T19:18:25Z
Raw Data: 01123456789abcdeff
==============================

Total devices discovered: 1
```

## Building

Build the main CLI application:
```bash
go build -o zigbee-cli cmd/zigbee-cli/main.go
```

Build the demo:
```bash
go build -o demo cmd/demo/main.go
```

## Testing

Run all tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test ./internal/zigbee/... -cover
```

## Development

### Adding New Device Types

Device types are determined in `parseZigbeeMessage()` in `serial.go`. To add new types:

1. Update the switch statement in `parseZigbeeMessage()`
2. Add corresponding test cases in `device_test.go`

### Customizing Device Parsing

The `parseZigbeeMessage()` function is simplified for demonstration. For production use:

1. Implement proper Zigbee protocol frame parsing
2. Extract actual device addresses from Zigbee frames
3. Parse additional device attributes (manufacturer, model, capabilities)

## Requirements

- Go 1.25.0 or later
- For real hardware: Sonoff Zigbee dongle connected via USB

## Dependencies

- `github.com/tarm/serial` - Serial port communication
- `golang.org/x/sys` - System calls

## License

See repository license file.
