package common

import (
	"reflect"
	"strings"
	"testing"
)

func TestMarshalAndUnMarshalRoundTrip(t *testing.T) {
	input := map[string]any{
		"order_id": "order-123",
		"amount":   int64(2499),
	}

	data, err := Marshal(input)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	got, err := UnMarshal(data)
	if err != nil {
		t.Fatalf("UnMarshal() error = %v", err)
	}

	want := map[string]any{
		"order_id": "order-123",
		"amount":   float64(2499),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("UnMarshal() = %#v, want %#v", got, want)
	}
}

func TestMarshalReturnsErrorForUnsupportedValue(t *testing.T) {
	data, err := Marshal(make(chan int))
	if err == nil {
		t.Fatal("Marshal() error = nil, want an error")
	}
	if data != nil {
		t.Errorf("Marshal() data = %v, want nil", data)
	}
}

func TestUnMarshalReturnsErrorForInvalidJSON(t *testing.T) {
	got, err := UnMarshal([]byte(`{"order_id":`))
	if err == nil {
		t.Fatal("UnMarshal() error = nil, want an error")
	}
	if got != nil {
		t.Errorf("UnMarshal() result = %#v, want nil", got)
	}
	if !strings.Contains(err.Error(), "unmarshal data:") {
		t.Errorf("UnMarshal() error = %q, want wrapped error", err)
	}
}
