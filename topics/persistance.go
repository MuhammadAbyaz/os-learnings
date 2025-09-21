package virtualization

import (
	"os"
)

func FileOpener() {
	file, err := os.Open("hello.txt")
	if err != nil {
		return
	}
	file.Write([]byte("Hello, World!"))
	defer file.Close()
}
