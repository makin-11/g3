package main

import (
	"fmt"
	"g3"
	"g3/internal/config"
	"g3/internal/csv"
	"g3/internal/ctx"
	"io"
	"log"
)

const fn = "cmd/output_45s.bin"

func main() {

	csv, err := csv.New(".")
	if err != nil {
		log.Fatalf("csv init failed: %v", err)
	}
	defer csv.Close()

	cfg, err := config.Load("cmd/config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	ctx := ctx.New(cfg, csv)

	f, err := g3.NewFileSource(fn, 4092)
	if err != nil {
		fmt.Println("File open error:", err)
		return
	}
	defer f.Close()

	// Receiver生成
	rx := g3.NewReceiver(cfg, ctx)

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
