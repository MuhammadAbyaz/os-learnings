package virtualization

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func MemVirtualizationTest() {
	p := new(int)
	*p = 0

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:
			*p++
			fmt.Println("Memory allocated:", p, ":", *p)
		case <-sigs:
			fmt.Println("Received interrupt, shutting down...")
			return
		}
	}
}
