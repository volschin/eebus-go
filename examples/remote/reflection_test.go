package main

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"golang.org/x/exp/jsonrpc2"
)

func TestDynamicReceiverProxyInvalidParams(t *testing.T) {
	for _, params := range []string{`[]`, `[{}]`} {
		if _, err := (dynamicReceiverProxy{}).Call(nil, "Foo", json.RawMessage(params)); !errors.Is(err, jsonrpc2.ErrInvalidParams) {
			t.Errorf("%s: expected ErrInvalidParams, got %v", params, err)
		}
	}
}

func TestTransformReturnValuesError(t *testing.T) {
	values := reflect.ValueOf(func() (error, error) { return errors.New("failed"), nil }).Call(nil)

	got, err := json.Marshal(transformReturnValues(values))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `["failed",null]` {
		t.Errorf("expected [\"failed\",null], got %s", got)
	}
}
