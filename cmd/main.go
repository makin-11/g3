package main

import (
	"flag"
	"fmt"
	"g3"
	"g3/internal/config"
	"io"
	"log"
)

const fn = "cmd/live_8msps_2026-07-24.bin"

func main() {

	prn := flag.Int("prn", 0, "PRN（0 なら 1〜32 を全部探す）")
	sec := flag.Int("t", 10, "トラッキング秒数")
	flag.Parse()
	debugprn := uint8(*prn)

	cfg, err := config.Load("cmd/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	f, err := g3.NewFileSource(fn, 8184)
	if err != nil {
		fmt.Println("File open error:", err)
		return
	}
	defer f.Close()

	// Receiver生成
	rx := g3.NewReceiver(cfg)

	for i := 0; i < (*sec)*1000; i++ {
		iq, err := f.ReadIQ()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}

		if debugprn != 0 {
			rx.ProcessDebug(iq, debugprn)
			continue
		}
		rx.Process(iq)
	}

}
