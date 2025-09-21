package virtualization

import (
	"fmt"
	"os"
	"time"
)

func VirtualizationTest() {
	if len(os.Args) < 1 {
		os.Exit(1)
	}
	programName := os.Args[1]
	for true {
		time.Tick(1 * time.Second)
		fmt.Println(programName)
	}
}
