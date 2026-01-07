package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	// fmt.Println("I hope I get the job!")
	f, err := os.Open("message.txt")
	if err != nil {
		fmt.Println("Error: " + err.Error())
	}
	defer f.Close()
	line := ""
	for {
		buf := make([]byte, 8)
		n, err := f.Read(buf)
		if err != nil {
			break
		}
		buf = buf[:n]
		if i := bytes.IndexByte(buf, '\n'); i != -1 {
			line += string(buf[:i])
			buf = buf[i+1:]
			fmt.Printf("read: %s\n", line)
			line = ""
		}
		line += string(buf)
	}
}
