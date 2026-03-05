package quotes

import "testing"

func TestNewClientError(t *testing.T) {
	err := NewClientError("foobar")
	result := err.Error()
	if result != "foobar" {
		t.Errorf("expected foobar, got %s", result)
	}
}
