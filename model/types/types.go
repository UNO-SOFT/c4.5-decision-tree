package model

// Node represents a node in the decision tree
type Node struct {
	Value      interface{} `json:"value,omitempty"`
	Feature    string      `json:"feature,omitempty"`
	Class      string      `json:"class,omitempty"`
	Children   []*Node     `json:"children,omitempty"`
	Threshold  float64     `json:"threshold,omitempty"`
	IsLeaf     bool        `json:"is_leaf"`
	Continuous bool        `json:"continuous,omitempty"`
}

// Model represents the trained decision tree model
type Model struct {
	Root         *Node             `json:"root"`
	FeatureTypes map[string]string `json:"feature_types"` // categorical, numerical, date, timestamp
	TargetName   string            `json:"target_name"`
	FeatureNames []string          `json:"feature_names"`
}

type Instance map[string]interface{}

// ColumnStats stores statistics about a column
type ColumnStats struct {
	UniqueValues  map[string]int
	Min           float64
	Max           float64
	Sum           float64
	Count         int
	IsNumeric     bool
	IsDate        bool
	IsTimestamp   bool
	IsCategorical bool
}

// DatasetStats stores statistics about the entire dataset
type DatasetStats struct {
	ColumnStats map[string]*ColumnStats
	RowCount    int
}
