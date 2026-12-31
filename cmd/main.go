package main

import (
	"bufio"
	"flag"
	"fmt"
	"g3"
	"g3/internal/config"
	"g3/internal/gnss"
	"io"
	"log"
	"os"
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

	out, err := os.Create("prompt.csv")
	if err != nil {
		fmt.Println("os.Create err:", err)
		return
	}
	defer out.Close()
	w := bufio.NewWriter(out)
	defer w.Flush()
	fmt.Fprintln(w, "ms,prn,i,q,fd")

	// Receiver生成
	rx := g3.NewReceiver(cfg)
	ms := 0
	rx.OnPrompt(func(sk gnss.SigKey, p complex128, fd float64) {
		fmt.Fprintf(w, "%d,%d,%f,%f,%f\n", ms, sk.Prn, real(p), imag(p), fd)
	})

	for i := 0; i < (*sec)*1000; i++ {
		ms = i
		iq, err := f.ReadIQ()
		if err != nil {
			if err != io.EOF {
				log.Println("read error:", err)
			}
			break
		}

		if debugprn != 0 {
			rx.ProcessDebug(iq, debugprn)
			continue
		}
		rx.Process(iq)
	}

}
