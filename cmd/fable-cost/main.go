package main

import (
	"claude-fable-cost/internal/pricing"
	"flag"
	"fmt"
)

func main() {
	inTok := flag.Int("in", 100000, "input tokens")
	outTok := flag.Int("out", 12000, "output tokens")
	cacheTok := flag.Int("cache", 0, "cached read tokens")
	tier := flag.String("tier", "standard", "standard | batch | fast")
	flag.Parse()
	cost := pricing.Estimate(*inTok, *outTok, *cacheTok, *tier)
	fmt.Printf("Tier=%s | Est=$%.4f\n", *tier, cost)
}
