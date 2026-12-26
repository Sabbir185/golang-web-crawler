package entity

type Rule struct {
	Selector string          `json:"selector,omitempty"`
	Attr     string          `json:"attr,omitempty"`
	Pattern  string          `json:"pattern,omitempty"`
	Split    string          `json:"split,omitempty"`
	Fields   map[string]Rule `json:"fields,omitempty"`
}

type Source struct {
	Name           string
	ListURL        string
	PageParam      string
	ItemURLPattern string
	Fields         map[string]Rule
}
