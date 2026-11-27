package proto

import (
	"bytes"
	"testing"

	codecpb "go.unistack.org/micro-proto/v5/codec"
	"go.unistack.org/micro/v5/codec"
)

func TestFrame(t *testing.T) {
	s := &codecpb.Frame{Data: []byte("test")}

	buf, err := NewCodec().Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, []byte(`test`)) {
		t.Fatalf("bytes not equal %s != %s", buf, `test`)
	}
}

func TestFrameFlatten(t *testing.T) {
	s := &struct {
		One  string
		Name *codecpb.Frame `json:"name" codec:"flatten"`
	}{
		One:  "xx",
		Name: &codecpb.Frame{Data: []byte("test")},
	}

	buf, err := NewCodec(codec.Flatten(true)).Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf, []byte(`test`)) {
		t.Fatalf("bytes not equal %s != %s", buf, `test`)
	}
}
