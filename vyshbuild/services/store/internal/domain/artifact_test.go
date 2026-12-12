package domain

import "testing"

func TestIdentifyUsesSHA256OfRawBytes(t *testing.T) {
	a := Identify([]byte("abc"))
	if a.Size != 3 || a.ID != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("unexpected artifact %+v", a)
	}
}
