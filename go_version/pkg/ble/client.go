package ble

import (
	"encoding/binary"
	"fmt"
	"time"

	"tinygo.org/x/bluetooth"
)

var adapter = bluetooth.DefaultAdapter

const (
	DeviceAddress = "80:AC:C8:68:E7:34"
	CharUUID      = "0000fff3-0000-1000-8000-00805f9b34fb"
)

var (
	CMD_HEADER byte = 0xBC
	CMD_FOOTER byte = 0x55
	POWER_ON        = []byte{0xBC, 0x01, 0x01, 0x01, 0x55}
)

type LEDController struct {
	device *bluetooth.Device
	char   *bluetooth.DeviceCharacteristic
}

func NewController() *LEDController {
	return &LEDController{}
}

func (c *LEDController) Connect() error {
	if err := adapter.Enable(); err != nil {
		return err
	}

	fmt.Printf("Scanning for %s...\n", DeviceAddress)
	var target bluetooth.ScanResult
	foundDevice := false
	err := adapter.Scan(func(a *bluetooth.Adapter, result bluetooth.ScanResult) {
		if result.Address.String() == DeviceAddress {
			target = result
			foundDevice = true
			a.StopScan()
		}
	})
	if err != nil {
		return err
	}

	if !foundDevice {
		return fmt.Errorf("device %s not found during scan", DeviceAddress)
	}

	fmt.Printf("Connecting to %s...\n", DeviceAddress)
	device, err := adapter.Connect(target.Address, bluetooth.ConnectionParams{})
	if err != nil {
		return err
	}
	c.device = &device

	services, err := device.DiscoverServices(nil)
	if err != nil {
		return err
	}

	for _, service := range services {
		chars, err := service.DiscoverCharacteristics(nil)
		if err != nil {
			continue
		}
		for _, char := range chars {
			if char.UUID().String() == CharUUID {
				c.char = &char
				break
			}
		}
		if c.char != nil {
			break
		}
	}

	if c.char == nil {
		return fmt.Errorf("characteristic %s not found", CharUUID)
	}

	fmt.Println("Connected. Sending Power ON...")
	_, err = c.char.WriteWithoutResponse(POWER_ON)
	return err
}

func (c *LEDController) SetHSV(h, s, v float64) error {
	// Hue: 0-360
	hueVal := uint16(h * 360) % 360
	// Saturation: 0-1000
	satVal := uint16(s * 1000)

	hBuf := make([]byte, 2)
	sBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(hBuf, hueVal)
	binary.BigEndian.PutUint16(sBuf, satVal)

	colorCmd := []byte{
		CMD_HEADER, 
		0x04, 0x06, 
		hBuf[0], hBuf[1], 
		sBuf[0], sBuf[1], 
		0x00, 0x00, 
		CMD_FOOTER,
	}

	if _, err := c.char.WriteWithoutResponse(colorCmd); err != nil {
		return err
	}

	time.Sleep(5 * time.Millisecond)

	// Brightness: 0-1000
	brightVal := uint16(v * 1000)
	bBuf := make([]byte, 2)
	binary.BigEndian.PutUint16(bBuf, brightVal)

	brightCmd := []byte{
		CMD_HEADER, 
		0x05, 0x06, 
		bBuf[0], bBuf[1], 
		0x00, 0x00, 0x00, 0x00, 
		CMD_FOOTER,
	}

	_, err := c.char.WriteWithoutResponse(brightCmd)
	return err
}

func (c *LEDController) Disconnect() {
	if c.device != nil {
		c.device.Disconnect()
	}
}
