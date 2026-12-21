package main

import (
	"fmt"
	"g3"
	"g3/internal/config"
	"io"
	"log"
)

const fn = "cmd/live_8msps_2026-07-24.bin"

func main() {

	cfg, err := config.Load("cmd/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	f, err := g3.NewFileSource(fn, 4092)
	if err != nil {
		fmt.Println("File open error:", err)
		return
	}
	defer f.Close()

	// Receiver生成
	rx := g3.NewReceiver(cfg)

	for i := 0; i < 20000; i++ {
		iq, err := f.ReadIQ()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}

		rx.ProcessPrn2(iq)

	}

}
