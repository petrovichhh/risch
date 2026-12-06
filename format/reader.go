package format

import (
	"bytes"
	"encoding/binary"
	"math"
)

type BinReader interface {
	ReadUint64() (uint64, bool)
	ReadUint32() (uint32, bool)
	ReadUint16() (uint16, bool)
	ReadFloat32() (float32, bool)
	ReadFloat64() (float64, bool)
	ReadRawBytesSep() (s []byte, ok bool)
	ReadRawNBytes(n int) ([]byte, bool)
	ReadString() (s string, ok bool)
	ReadByte() (byte, bool)
	CheckFinishUnit() bool
	CheckEof() bool
	Pos() int
	Slice(beg, end int) []byte
}

type BinReaderDefault struct {
	buf []byte
	pos int
}

func NewBinReader(buf []byte) *BinReaderDefault {
	return &BinReaderDefault{
		buf: buf,
	}
}

func (br *BinReaderDefault) ReadUint64() (uint64, bool) {
	if len(br.buf[br.pos:]) < 8 {
		return 0, false
	}
	n := binary.BigEndian.Uint64(br.buf[br.pos:])
	br.pos += 8
	return n, true
}

func (br *BinReaderDefault) ReadUint32() (uint32, bool) {
	if len(br.buf[br.pos:]) < 4 {
		return 0, false
	}
	n := binary.BigEndian.Uint32(br.buf[br.pos:])
	br.pos += 4
	return n, true
}

func (br *BinReaderDefault) ReadUint16() (uint16, bool) {
	if len(br.buf[br.pos:]) < 2 {
		return 0, false
	}
	n := binary.BigEndian.Uint16(br.buf[br.pos:])
	br.pos += 2
	return n, true
}

func (br *BinReaderDefault) ReadFloat32() (float32, bool) {
	if len(br.buf[br.pos:]) < 4 {
		return 0, false
	}
	n := binary.BigEndian.Uint32(br.buf[br.pos:])
	br.pos += 4
	return math.Float32frombits(n), true
}

func (br *BinReaderDefault) ReadFloat64() (float64, bool) {
	if len(br.buf[br.pos:]) < 8 {
		return 0, false
	}
	n := binary.BigEndian.Uint64(br.buf[br.pos:])
	br.pos += 8
	return math.Float64frombits(n), true
}

func (br *BinReaderDefault) ReadBlock() ([]byte, bool) {
	n, ok := br.ReadUint32()
	if !ok || int(n) > (len(br.buf)-br.pos) {
		return nil, false
	}
	b := br.buf[br.pos : br.pos+int(n)]
	br.pos += int(n)
	return b, true
}

// ReadRawNBytes returns raw bytes of length n.
func (br *BinReaderDefault) ReadRawNBytes(n int) ([]byte, bool) {
	if n > len(br.buf)-br.pos {
		return nil, false
	}
	b := br.buf[br.pos : br.pos+n]
	br.pos += n
	return b, true
}

// ReadRawBytesSep returns raw bytes until 0 separator.
// The bytes stop being valid at the next read call.
func (br *BinReaderDefault) ReadRawBytesSep() (s []byte, ok bool) {
	s, br.pos, ok = readVar(br.buf, br.pos)
	return
}

func (br *BinReaderDefault) ReadString() (string, bool) { // TODO: add string buffer table lookup to reduce process memory footprint
	buf, ok := br.ReadRawBytesSep()
	return string(buf), ok
}

func (br *BinReaderDefault) ReadByte() (byte, bool) {
	if len(br.buf[br.pos:]) == 0 {
		return 0, false
	}
	b := br.buf[br.pos]
	br.pos++
	return b, true
}

func (br *BinReaderDefault) CheckFinishUnit() bool {
	if len(br.buf[br.pos:]) == 0 {
		return false
	}
	if br.buf[br.pos] == UnitSeparator {
		br.pos++
		return true
	}
	return false
}

func (br *BinReaderDefault) CheckEof() bool {
	return br.pos >= len(br.buf)
}

func (br *BinReaderDefault) Pos() int {
	return br.pos
}

func (br *BinReaderDefault) Slice(beg, end int) []byte {
	return br.buf[beg:end]
}

func readVar(buf []byte, offset int) ([]byte, int, bool) {
	b := buf[offset:]
	if i := bytes.IndexByte(b, VarSeparator); i >= 0 {
		return b[:i], offset + i + 1, true
	}
	return nil, offset, false
}
