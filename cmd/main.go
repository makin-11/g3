package main

import (
	"fmt"

	"g2/internal/config"
	"g2/internal/ctx"
	"g2/internal/export/csv"
	"g2/internal/receiver"
	"g2/internal/source"
	"io"
	"log"
)

func main() {

	csv, err := csv.New("logs")
	if err != nil {
		log.Fatalf("csv init failed: %v", err)
	}
	defer csv.Close()

	cfg, err := config.Load("cmd/config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	ctx := ctx.New(cfg, csv)

	//fn := "iq.bin"
	fn := "cmd/output_45s.bin"

	fmt.Println("======== Read file:", fn, "========")

	f, err := source.NewFileSource(fn, 4092)
	if err != nil {
		fmt.Println("File open error:", err)
		return
	}
	defer f.Close()

	// Receiver生成
	rx := receiver.NewReceiver(cfg, ctx)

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
