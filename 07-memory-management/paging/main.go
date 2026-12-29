// Paging: a virtual address is split into a page number and an offset within the page.
package main

import (
	"fmt"
	"os"
)

const pageSize = 4096

func main() {
	// The page table says which physical frame holds each virtual page.
	pageTable := map[int]int{0: 5, 1: 2, 2: 7}

	fmt.Printf("this machine's page size: %d bytes\n", os.Getpagesize())
	fmt.Println("page table (page -> frame):", pageTable)
	fmt.Println()

	for _, virtual := range []int{0x0042, 0x1ABC, 0x2FFF, 0x5000} {
		page := virtual / pageSize   // which page
		offset := virtual % pageSize // where inside the page

		frame, ok := pageTable[page]
		if !ok {
			// A real kernel would load the page, or kill the process for a bad address.
			fmt.Printf("virtual %#06x: page %d not mapped -> PAGE FAULT\n", virtual, page)
			continue
		}
		physical := frame*pageSize + offset // same offset, different base
		fmt.Printf("virtual %#06x: page %d, offset %4d -> frame %d, physical %#06x\n",
			virtual, page, offset, frame, physical)
	}
}
