package shape

import "encoding/json"

var defaultShape = json.RawMessage(`{
  "name": "text",
  "brand": "text",
  "price": 1,
  "original_price": 1,
  "currency": "text",
  "product_number": "text",
  "category": "text",
  "breadcrumb": ["text"],
  "in_stock": true,
  "color": "text",
  "sizes": ["text"],
  "material": "text",
  "description": "text",
  "features": ["text"],
  "author": "text",
  "date": "text",
  "rating": 1,
  "review_count": 1,
  "image_urls": ["https://"],
  "url": "https://",
  "size_chart": [{"size": "text", "measurement": "text", "value": 1, "unit": "text"}],
  "reviews": [{"date": "text", "rating": 1, "title": "text", "text": "text", "reviewer": "text"}]
}`)

func Default() json.RawMessage {
	return defaultShape
}
