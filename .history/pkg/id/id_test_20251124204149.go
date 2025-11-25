package id

import "testing"

func TestGenerateCardID(t *testing.T) {
	for i := 0; i < 25; i++ {
		id, err := GenerateCardID()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(id) != 5 {
			t.Fatalf("expected length 5 got %d", len(id))
		}
		for _, ch := range id {
			if ch == 'I' || ch == 'L' || ch == 'O' || ch == '0' || ch == '1' {
				t.Fatalf("ambiguous char present: %c in %s", ch, id)
			}
		}
	}
}
