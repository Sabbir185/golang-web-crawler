package entity

type Rule struct {
	Selector string          `json:"selector,omitempty"`
	Attr     string          `json:"attr,omitempty"`
	Pattern  string          `json:"pattern,omitempty"`
	Split    string          `json:"split,omitempty"`
	Join     string          `json:"join,omitempty"`
	Fields   map[string]Rule `json:"fields,omitempty"`
	Stock    *StockPaths     `json:"stock,omitempty"`
}

type StockPaths struct {
	Names        string `json:"names"`
	VariantNames string `json:"variant_names"`
	VariantIDs   string `json:"variant_ids"`
	StockIDs     string `json:"stock_ids"`
	Quantities   string `json:"quantities"`
}

type Source struct {
	Name           string
	ListURL        string
	PageParam      string
	ItemURLPattern string
	Fields         map[string]Rule
}
