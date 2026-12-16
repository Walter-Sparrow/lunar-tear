package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"lunar-tear/server/internal/runtime"
)

type report struct {
	Served []int32 `json:"served"`
}

func main() {
	masterData := flag.String("master-data", "assets/release/20240404193219.bin.e", "master data .bin.e path")
	out := flag.String("out", "", "write the JSON here instead of stdout")
	flag.Parse()

	holder, err := runtime.NewHolder(*masterData)
	if err != nil {
		log.Fatalf("load master data: %v", err)
	}

	data, err := json.Marshal(report{Served: holder.Get().Mission.ServedIds()})
	if err != nil {
		log.Fatalf("encode report: %v", err)
	}
	data = append(data, '\n')

	if *out == "" {
		if _, err := os.Stdout.Write(data); err != nil {
			log.Fatalf("write report: %v", err)
		}

		return
	}

	if err := os.WriteFile(*out, data, 0o644); err != nil {
		log.Fatalf("write %s: %v", *out, err)
	}
}
