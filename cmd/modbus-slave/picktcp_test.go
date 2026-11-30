package main

import (
	"net"
	"testing"
)

func TestPickTCP(t *testing.T) {
	if got := pickTCP("127.0.0.1:1"); got != "127.0.0.1:1" {
		t.Errorf("a single address must stay as it is, got %q", got)
	}
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	freeAddr := free.Addr().String()
	free.Close()

	if got := pickTCP(busy.Addr().String() + ", " + freeAddr); got != freeAddr {
		t.Errorf("busy first address: got %q, want %q", got, freeAddr)
	}
	if got := pickTCP(freeAddr + "," + busy.Addr().String()); got != freeAddr {
		t.Errorf("free first address: got %q, want %q", got, freeAddr)
	}
	if got := pickTCP(busy.Addr().String() + "," + busy.Addr().String()); got != busy.Addr().String() {
		t.Errorf("nothing free: got %q, want the first address", got)
	}
}
