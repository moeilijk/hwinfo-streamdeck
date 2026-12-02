package streamdeckplugin

import (
	"encoding/json"
	"testing"
)

// The core stores the keys a product names and no other key it does not know.
func TestProductDataIsKeptByKey(t *testing.T) {
	keys := []string{"b", "a"}
	raw := []byte(`{"pollInterval":500,"a":{"x":1},"b":"two","c":3,"d":null}`)
	data := pickProductData(raw, keys)
	if len(data) != 2 || string(data["a"]) != `{"x":1}` || string(data["b"]) != `"two"` {
		t.Fatalf("picked %v, want a and b", data)
	}
	out, err := appendProductData([]byte(`{"pollInterval":500}`), data, keys)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"pollInterval":500,"b":"two","a":{"x":1}}` {
		t.Errorf("written as %s", out)
	}
	if out, _ := appendProductData([]byte(`{}`), data, keys); string(out) != `{"b":"two","a":{"x":1}}` {
		t.Errorf("an empty core object is written as %s", out)
	}
	if out, _ := appendProductData([]byte(`{"x":1}`), nil, keys); string(out) != `{"x":1}` {
		t.Errorf("no product data is written as %s", out)
	}
	if pickProductData([]byte(`{"a":null}`), keys) != nil || pickProductData(raw, nil) != nil {
		t.Errorf("a null value or a product without keys must give nothing")
	}
}

// A change makes a new ProductData: a copy of the settings taken earlier
// still holds what it held.
func TestProductDataChangeLeavesCopiesAlone(t *testing.T) {
	before := ProductData{"a": json.RawMessage(`1`)}
	after := before.with(func(d ProductData) {
		d["a"] = json.RawMessage(`2`)
		d["b"] = json.RawMessage(`3`)
	})
	if string(before["a"]) != `1` || len(before) != 1 {
		t.Errorf("the earlier copy changed: %v", before)
	}
	if string(after["a"]) != `2` || string(after["b"]) != `3` {
		t.Errorf("the change is missing: %v", after)
	}
	if got := ProductData(nil).with(func(d ProductData) { d["a"] = json.RawMessage(`1`) }); len(got) != 1 {
		t.Errorf("a change on nothing gave %v", got)
	}
}
