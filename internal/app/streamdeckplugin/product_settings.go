package streamdeckplugin

import (
	"bytes"
	"encoding/json"
)

// productData is what a product stores in the global settings or with a
// settings tile: the keys it names in productInfo.GlobalKeys and productInfo.TileKeys,
// each with its JSON value. The core stores these keys on the same level of
// the JSON object as its own fields and knows nothing of their content.
//
// A productData that is stored is never changed again: a change makes a new
// one. A copy of the settings can therefore be read without the lock.
type productData map[string]json.RawMessage

// with returns a copy of d in which change has been applied.
func (d productData) with(change func(productData)) productData {
	out := make(productData, len(d)+1)
	for k, v := range d {
		out[k] = v
	}
	change(out)
	return out
}

// pickProductData takes the keys of the product out of a JSON object.
func pickProductData(raw []byte, keys []string) productData {
	if len(keys) == 0 {
		return nil
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil
	}
	var out productData
	for _, k := range keys {
		v, ok := all[k]
		if !ok || bytes.Equal(v, []byte("null")) {
			continue
		}
		if out == nil {
			out = productData{}
		}
		out[k] = v
	}
	return out
}

// appendProductData adds the keys of the product to a JSON object the core
// wrote, in the order of keys.
func appendProductData(core []byte, data productData, keys []string) ([]byte, error) {
	if len(data) == 0 {
		return core, nil
	}
	buf := bytes.NewBuffer(make([]byte, 0, len(core)+64))
	buf.Write(core[:len(core)-1])
	for _, k := range keys {
		v, ok := data[k]
		if !ok {
			continue
		}
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		name, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		buf.Write(name)
		buf.WriteByte(':')
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

type coreGlobalSettings globalSettings

// MarshalJSON writes the core's fields and then the keys of the product.
func (gs globalSettings) MarshalJSON() ([]byte, error) {
	core, err := json.Marshal(coreGlobalSettings(gs))
	if err != nil {
		return nil, err
	}
	return appendProductData(core, gs.Product, productInfo.GlobalKeys)
}

// UnmarshalJSON reads the core's fields and keeps the keys of the product.
func (gs *globalSettings) UnmarshalJSON(raw []byte) error {
	if err := json.Unmarshal(raw, (*coreGlobalSettings)(gs)); err != nil {
		return err
	}
	gs.Product = pickProductData(raw, productInfo.GlobalKeys)
	return nil
}

type coreSettingsTileSettings settingsTileSettings

// MarshalJSON writes the core's fields and then the keys of the product.
func (ts settingsTileSettings) MarshalJSON() ([]byte, error) {
	core, err := json.Marshal(coreSettingsTileSettings(ts))
	if err != nil {
		return nil, err
	}
	return appendProductData(core, ts.Product, productInfo.TileKeys)
}

// UnmarshalJSON reads the core's fields and keeps the keys of the product.
func (ts *settingsTileSettings) UnmarshalJSON(raw []byte) error {
	if err := json.Unmarshal(raw, (*coreSettingsTileSettings)(ts)); err != nil {
		return err
	}
	ts.Product = pickProductData(raw, productInfo.TileKeys)
	return nil
}
