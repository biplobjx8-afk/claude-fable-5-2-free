package pricing

type Tier struct {
	InputPerM  float64
	OutputPerM float64
	CacheReadM float64
}

var Tiers = map[string]Tier{
	"standard": {InputPerM: 8.0, OutputPerM: 40.0, CacheReadM: 0.20},
	"batch":    {InputPerM: 4.0, OutputPerM: 20.0, CacheReadM: 0.20},
	"fast":     {InputPerM: 16.0, OutputPerM: 80.0, CacheReadM: 0.20},
}

func Estimate(inTok, outTok, cacheTok int, tier string) float64 {
	t, ok := Tiers[tier]
	if !ok {
		t = Tiers["standard"]
	}
	return (float64(inTok)*t.InputPerM + float64(outTok)*t.OutputPerM + float64(cacheTok)*t.CacheReadM) / 1_000_000.0
}
