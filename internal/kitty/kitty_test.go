package kitty

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkGetFontSize(b *testing.B) {
	for b.Loop() {
		if _, err := GetFontSize(); err != nil {
			b.Fatal(err)
		}
	}
}

func TestKittyReadTime(t *testing.T) {
	start := time.Now()
	_, err := GetFontSize()
	elapsed := time.Since(start)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(elapsed.Nanoseconds())
}
