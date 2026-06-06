package main

import (
	"fmt"
	// "log"
)

func main() {
	// // // Define the file path and the data to save
	// filename := "test.txt"
	// content := []byte("Hello, this is my dataaaaaa!")

	// // Call the function
	// err := SaveData2(filename, content)
	// if err != nil {
	// 	log.Fatalf("Failed to save data: %v", err)
	// }

	// fmt.Printf("Successfully saved data to %s\n", filename)

	record := []byte("Update A to B")
	entry := createEntry(record)
	fmt.Printf("Created entry: %x\n", entry)

	fakeEntry := make([]byte, len(entry))
	copy(fakeEntry, entry)

	for i := 8; i < len(fakeEntry); i++ {
		fakeEntry[i] ^= 0xFF // Corrupt the entry by flipping bits
	}
	
	entryData, err := validateEntry(fakeEntry)
	if err != nil {
		fmt.Printf("Entry validation failed: %v\n", err)
	} else {
		fmt.Printf("Entry is valid. Data: %s\n", string(entryData))
	}
}