package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	wilksipf "github.com/nbkdevs/wilks-ipf-calculator"
)

func main() {
	sex := flag.String("sex", "male", "male or female")
	bw := flag.Float64("bw", 83, "bodyweight")
	total := flag.Float64("total", 600, "powerlifting total")
	unit := flag.String("unit", "kg", "kg or lb")
	eq := flag.String("eq", "raw", "raw or equipped (for IPF GL)")
	flag.Parse()

	res, err := wilksipf.Calculate(*bw, *total, *sex, *unit, wilksipf.Equipment(*eq))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))
}
