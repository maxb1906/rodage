package gpu

import "testing"

func render(w, h, frame int) []byte {
	b := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := Pattern(x, y, frame)
			copy(b[(y*w+x)*4:], []byte{c[0], c[1], c[2], 255})
		}
	}
	return b
}

func TestVerify(t *testing.T) {
	b := render(64, 64, 17)
	if n := Verify(64, 64, 17, b); n != 0 {
		t.Fatal(n)
	}
	b[0]++ // écart de 1 toléré
	b[4*10+1] += 3
	b[4*20+2] ^= 0x80
	if n := Verify(64, 64, 17, b); n != 2 {
		t.Fatal(n)
	}
	if n := Verify(64, 64, 18, render(64, 64, 17)); n == 0 {
		t.Fatal("mauvaise image acceptée")
	}
	if n := Verify(8, 8, 0, make([]byte, 10)); n != 64 {
		t.Fatal(n)
	}
}
