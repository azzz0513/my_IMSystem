package bitmap

import "testing"

func TestBitmap_Set(t *testing.T) {
	b := NewBitmap(100)

	b.Set("aaaa")
	b.Set("bbbb")
	b.Set("aaaa")
	b.Set("cccc")

	for _, bit := range b.bits {
		t.Logf("%b, %v", bit, bit)
	}

}
