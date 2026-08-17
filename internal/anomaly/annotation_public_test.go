package anomaly

import (
	"testing"

	"github.com/goldchain/pricer/internal/model"
)

func TestPriceFluctuationAtThresholdIsAllowed(t *testing.T) {
	r := rules()
	r.PriceFluctuationThreshold = 0.25
	d := New(r)
	gold := model.GoldPrice{PricePerGram: 125, PrevClose: 100}
	if got := d.PriceFluctuation(gold); len(got) != 0 {
		t.Fatalf("anomalies = %v, want none", got)
	}
}
