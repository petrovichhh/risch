package main

import (
	"io"
	"os"
	"testing"
)

func TestReadFile(t *testing.T) {
	var b [1024]byte
	f, err := os.Open("test_data/1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err = f.Close()
	}()
	n, err := f.Read(b[:])
	if err != nil {
		t.Fatal(err)
	}

	var check [1]byte
	_, err = f.Read(check[:])
	if err != nil && err != io.EOF {
		t.Fatal(err)
	}
	t.Log(string(b[:n]))
}
