package main

import (
	"errors"
	"hash/crc32"
	"resch/format"
)

const (
	MaxMessageSize = 2048
)

type (
	MessageID = string
	ClientID  = string
	SausageID = string
)

const (
	MessageHeaderVersionFormat = 1
	PayloadTypeRaw             = 1
)

var (
	UnmarshalBinErr = errors.New("unmarshal failed")
	ChecksumErr     = errors.New("checksum failed")
)

type Message struct {
	// header
	FormatVersion uint16
	ClientID      ClientID
	SausageID     SausageID

	// payload
	MessageID   MessageID
	PayloadType uint16
	PayloadData []byte
}

func (m *Message) Marshal(bw *format.BinWriterDefault) {
	beg := bw.Len()
	bw.WriteUInt16(m.FormatVersion)
	bw.WriteString(m.ClientID)
	bw.WriteString(m.SausageID)
	bw.WriteString(m.MessageID)
	bw.WriteUInt16(m.PayloadType)
	bw.WriteUInt32(uint32(len(m.PayloadData)))
	bw.WriteBytes(m.PayloadData...)
	bw.WriteUInt32(crc32.ChecksumIEEE(bw.Slice(beg, bw.Len())))
}

func (m *Message) Unmarshal(br format.BinReader) error {
	var ok bool
	beg := br.Pos()
	m.FormatVersion, ok = br.ReadUint16()
	if !ok {
		return UnmarshalBinErr
	}
	m.ClientID, ok = br.ReadString()
	if !ok {
		return UnmarshalBinErr
	}
	m.SausageID, ok = br.ReadString()
	if !ok {
		return UnmarshalBinErr
	}
	m.MessageID, ok = br.ReadString()
	if !ok {
		return UnmarshalBinErr
	}
	m.PayloadType, ok = br.ReadUint16()
	if !ok {
		return UnmarshalBinErr
	}
	var payloadSize uint32
	payloadSize, ok = br.ReadUint32()
	if !ok {
		return UnmarshalBinErr
	}
	m.PayloadData, ok = br.ReadRawNBytes(int(payloadSize))
	if !ok {
		return UnmarshalBinErr
	}
	end := br.Pos()
	checkSum, ok := br.ReadUint32()
	if !ok {
		return UnmarshalBinErr
	}
	checkSumCalc := crc32.ChecksumIEEE(br.Slice(beg, end))
	if checkSum != checkSumCalc {
		return ChecksumErr
	}
	return nil
}
