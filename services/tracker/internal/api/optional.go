package api

import "encoding/json"

// optional is a field in a PATCH request. A plain pointer cannot tell these
// apart, but a partial update has to:
//
//	{}                    Set=false             leave the value alone
//	{"cover_url": null}   Set=true, Value=nil   clear the value
//	{"cover_url": "..."}  Set=true, Value=&...  change the value
type optional[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON is called by encoding/json only when the field is present in the
// request, including when it is null.
func (o *optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	return json.Unmarshal(data, &o.Value)
}
