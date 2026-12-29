package modelx

import (
	"encoding/json"
)

type PackConfig struct {
	RarityRates map[string]float64 `json:"rarity_rates"`
	// Pity guarantees a rarity: a player who misses it that many cards in a row,
	// less one, gets it on the next. 10 makes the 10th card certain.
	Pity map[string]int32 `json:"pity,omitempty"`
	// Title goes to a player who owns every card. An event pack gives its own name instead.
	Title string `json:"title,omitempty" validate:"max=100"`
}

func (c PackConfig) String() string {
	raw, _ := json.Marshal(c)
	return string(raw)
}

// PackConfig decodes the config column. The column is written only from a
// PackConfig, so a value that does not decode reads as the empty config.
func (p Pack) PackConfig() PackConfig {
	var config PackConfig
	_ = json.Unmarshal([]byte(p.Config), &config)
	return config
}
