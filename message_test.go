package main

import (
	"bytes"
	"resch/format"
	"testing"
)

func TestMessage_MarshalUnmarshal(t *testing.T) {
	msg := Message{
		FormatVersion: MessageHeaderVersionFormat,
		ClientID:      "clientID",
		SausageID:     "sausageID",
		MessageID:     "messageID",
		PayloadType:   1,
		PayloadData:   []byte("iampayloadbro"),
	}
	bw := format.NewBinWriter(nil)
	msg.Marshal(bw)
	bin1 := bw.Bytes()

	br := format.NewBinReader(bin1)
	msg2 := Message{}
	err := msg2.Unmarshal(br)
	if err != nil {
		t.Error(err)
	}
	bw.Reset()
	msg2.Marshal(bw)

	if bytes.Compare(bin1, bw.Bytes()) != 0 {
		t.Error("bins are not equal")
	}
}
