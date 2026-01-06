package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// fmt.Println("I hope I get the job!")
	f, err := os.Open("message.txt")
	if err != nil {
		fmt.Println("Error: " + err.Error())
	}
	defer f.Close()
	buf := make([]byte, 8)
	for {
		n1, err := f.Read(buf)
		if err != nil {
			if err != io.EOF {
				fmt.Println("Something bad " + err.Error())
				return

			}
			// fmt.Println("\n\n \t ** End of file **\t \n ")
			break

		}
		fmt.Println("read: " + string(buf[:n1]))
	}
}
