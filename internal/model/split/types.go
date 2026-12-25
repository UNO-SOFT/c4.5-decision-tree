// split/types.go
package split

import (
	"github.com/UNO-SOFT/c4.5-decision-tree/internal/model/cache"
	t "github.com/UNO-SOFT/c4.5-decision-tree/internal/model/types"
)

// SplitResult holds the result of a feature split evaluation
type SplitResult struct {
	Value        interface{}
	Feature      string
	GainRatio    float64
	Threshold    float64
	IsContinuous bool
}

// SplitContext holds the context data needed for split evaluation
type SplitContext struct {
	FeatureTypes     map[string]string
	ExcludedFeatures map[string]bool
	Cache            *cache.FeatureCache
	TargetFeature    string
	Instances        []t.Instance
	Features         []string
	BaseEntropy      float64
}
