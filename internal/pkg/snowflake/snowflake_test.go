package snowflake

import (
	"testing"
)

func TestNewNode(t *testing.T) {
	_, err := NewNode(0)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	_, err = NewNode(8)
	if err == nil {
		t.Error("expected error for nodeID > 7, got nil")
	}
}

func TestGenerateUnique(t *testing.T) {
	node, err := NewNode(1)
	if err != nil {
		t.Fatalf("failed to create node: %v", err)
	}

	m := make(map[int64]bool)
	count := 10000

	for i := 0; i < count; i++ {
		id := node.Generate()
		if m[id] {
			t.Errorf("generated duplicate id: %d", id)
		}
		m[id] = true
	}
}
