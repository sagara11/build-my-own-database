package main

import (
	"encoding/binary"
	"hash/crc32"
	"fmt"
)

type LogEntry struct {
	checkSum   	uint32
	size 		uint32
	data 		[]byte
}

func createEntry(data []byte) []byte {
	buf := make([]byte, 8+len(data))
	size := uint32(len(data))
	checkSum := crc32.ChecksumIEEE(data) // Replace with actual checksum calculation

	binary.BigEndian.PutUint32(buf[0:4], checkSum)
	binary.BigEndian.PutUint32(buf[4:8], size)
	copy(buf[8:], data)

	return buf
}

func validateEntry(raw []byte) ([]byte, error) {
	if len(raw) < 8 {
		return nil, fmt.Errorf("Invalid entry: size is less than 8 bytes")
	}

	checkSum := binary.BigEndian.Uint32(raw[0:4])
	expectedCheckSum := crc32.ChecksumIEEE(raw[8:])
	data := raw[8:]

	if checkSum != expectedCheckSum {
		return nil, fmt.Errorf("Invalid entry: checksum does not match")
	}

	return data, nil
}