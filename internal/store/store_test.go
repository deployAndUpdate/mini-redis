package store

import (
	"strconv"
	"sync"
	"testing"
)

func TestSetGetDel(t *testing.T) {
	s := New()

	if _, ok := s.Get("missing"); ok {
		t.Fatal("expected missing key")
	}

	s.Set("k", "v")
	if v, ok := s.Get("k"); !ok || v != "v" {
		t.Fatalf("got %q, %v; want \"v\", true", v, ok)
	}

	s.Del("k")
	if _, ok := s.Get("k"); ok {
		t.Fatal("expected key to be deleted")
	}
}

func TestConcurrentSetGet(t *testing.T) {
	s := New()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			s.Set("k"+strconv.Itoa(i), strconv.Itoa(i))
		}(i)
		go func(i int) {
			defer wg.Done()
			s.Get("k" + strconv.Itoa(i))
		}(i)
	}
	wg.Wait()

	for i := 0; i < 100; i++ {
		if v, ok := s.Get("k" + strconv.Itoa(i)); !ok || v != strconv.Itoa(i) {
			t.Fatalf("key k%d: got %q, %v", i, v, ok)
		}
	}
}

func TestChannelFIFO(t *testing.T) {
	s := New()

	if _, err := s.ReadFromChan("q"); err == nil {
		t.Fatal("expected error for unknown channel")
	}

	for i := 0; i < 3; i++ {
		if err := s.SetToChan("q", "n", strconv.Itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 3; i++ {
		msg, err := s.ReadFromChan("q")
		if err != nil {
			t.Fatal(err)
		}
		if msg["n"] != strconv.Itoa(i) {
			t.Fatalf("got %v, want n=%d", msg, i)
		}
	}

	if _, err := s.ReadFromChan("q"); err == nil {
		t.Fatal("expected empty channel error")
	}
}

func TestCloseChan(t *testing.T) {
	s := New()

	if err := s.CloseChan("nope"); err == nil {
		t.Fatal("expected error for unknown channel")
	}
	if _, err := s.CreateChan("q"); err != nil {
		t.Fatal(err)
	}
	if err := s.CloseChan("q"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadFromChan("q"); err == nil {
		t.Fatal("expected error after close")
	}
}

func TestValidation(t *testing.T) {
	s := New()
	if _, err := s.CreateChan(""); err == nil {
		t.Fatal("expected error for empty name")
	}
	if err := s.SetToChan("", "k", "v"); err == nil {
		t.Fatal("expected error for empty name")
	}
	if err := s.SetToChan("q", "", "v"); err == nil {
		t.Fatal("expected error for empty key")
	}
}
