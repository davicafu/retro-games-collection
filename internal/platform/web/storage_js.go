//go:build js && wasm

package web

import (
	"fmt"
	"syscall/js"
)

// LocalStorage is the records.Storage of one key in the browser's
// localStorage. Unreadable data is set aside under key.bad.
type LocalStorage string

// Read returns the key's value, or nil when it has none.
func (k LocalStorage) Read() (data []byte, err error) {
	err = guard(func() {
		if v := localStorage().Call("getItem", string(k)); !v.IsNull() {
			data = []byte(v.String())
		}
	})
	return data, err
}

// Write stores data under the key; a full or blocked storage is an error
// and leaves the old value.
func (k LocalStorage) Write(data []byte) error {
	return guard(func() { localStorage().Call("setItem", string(k), string(data)) })
}

// SetAside moves the key's value to key.bad.
func (k LocalStorage) SetAside() error {
	return guard(func() {
		s := localStorage()
		if v := s.Call("getItem", string(k)); !v.IsNull() {
			s.Call("setItem", string(k)+".bad", v)
		}
		s.Call("removeItem", string(k))
	})
}

func localStorage() js.Value { return js.Global().Get("localStorage") }

// guard turns a JavaScript exception, such as storage blocked in a private
// window or over its quota, into an error.
func guard(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("browser storage: %v", r)
		}
	}()
	f()
	return nil
}
