package acpfeed

import (
	"encoding/json"
	"slices"
)

// MarshalJSON omits response-only update IDs when reusing products from a feed.
func (r UpsertProductsRequest) MarshalJSON() ([]byte, error) {
	for i := range r.Products {
		if r.Products[i].LastUpdateId != nil {
			r.Products = slices.Clone(r.Products)
			for j := i; j < len(r.Products); j++ {
				r.Products[j].LastUpdateId = nil
			}
			break
		}
	}
	type request UpsertProductsRequest
	return json.Marshal(request(r))
}
