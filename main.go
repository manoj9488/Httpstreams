package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)


func main() {

	file, err :=os.Open("msg.txt")
	if err != nil {
	fmt.Println("Error opening file:", err)
	}
	defer file.Close()

	buf := make([]byte, 8)

	currentline :=""
	
	for {
		n, err := file.Read(buf)
		if n > 0 {
		  chanks := string(buf[:n])
		  parts := strings.Split(chanks, "\n")

		  for i := 0; i < len(parts)-1; i++ {
			fmt.Printf("read: %s%s\n", currentline, parts[i])
			currentline = ""
		}
		currentline += parts[len(parts)-1]
		}
		if err == io.EOF {
			break
		}
	}
	if currentline != "" {
	fmt.Printf("read: %s\n", currentline)
}

}
