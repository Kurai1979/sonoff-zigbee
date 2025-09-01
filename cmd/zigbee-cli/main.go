package main

import "github.com/Kurai1979/sonoff-zigbee/internal/zigbee"

func main() {
	zigbee.ReadFromDongle("/dev/ttyUSB0", 115200)
}
