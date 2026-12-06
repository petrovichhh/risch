package format

import (
	"encoding/binary"
	"io"
	"math"
)

const (
	VarSeparator  = 0x0
	UnitSeparator = 0xFE
)

type BinWriterDefault struct {
	buf []byte
	wr  io.Writer
}

func NewBinWriter(w io.Writer) *BinWriterDefault {
	return NewBinWriterSize(w, 0)
}

func NewBinWriterSize(w io.Writer, size int) *BinWriterDefault {
	if w == nil {
		w = io.Discard
	}
	size = max(size, 0)
	return &BinWriterDefault{
		wr:  w,
		buf: make([]byte, 0, size),
	}
}

func (bw *BinWriterDefault) Bytes() []byte {
	return bw.buf
}

func (bw *BinWriterDefault) Len() int {
	return len(bw.buf)
}

func (bw *BinWriterDefault) Reset() {
	bw.buf = bw.buf[:0]
}

func (bw *BinWriterDefault) WriteByte(x byte) {
	bw.buf = append(bw.buf, x)
}

func (bw *BinWriterDefault) WriteUInt64(x uint64) {
	bw.buf = binary.BigEndian.AppendUint64(bw.buf, x)
}

func (bw *BinWriterDefault) WriteUInt32(x uint32) {
	bw.buf = binary.BigEndian.AppendUint32(bw.buf, x)
}

func (bw *BinWriterDefault) WriteUInt16(x uint16) {
	bw.buf = binary.BigEndian.AppendUint16(bw.buf, x)
}

func (bw *BinWriterDefault) WriteFloat32(x float32) {
	bw.buf = binary.BigEndian.AppendUint32(bw.buf, math.Float32bits(x))
}

func (bw *BinWriterDefault) WriteFloat64(x float64) {
	bw.buf = binary.BigEndian.AppendUint64(bw.buf, math.Float64bits(x))
}

func (bw *BinWriterDefault) WriteUInt32ToPos(x uint32, pos int) {
	binary.BigEndian.PutUint32(bw.buf[pos:], x)
}

func (bw *BinWriterDefault) WriteByteToPos(x byte, pos int) {
	bw.buf[pos] = x
}

func (bw *BinWriterDefault) WriteUint16ToPos(x uint16, pos int) {
	binary.BigEndian.PutUint16(bw.buf[pos:], x)
}

func (bw *BinWriterDefault) WriteString(s string) {
	bw.buf = append(bw.buf, s...)
	bw.buf = append(bw.buf, VarSeparator)
}

func (bw *BinWriterDefault) WriteBytes(x ...byte) {
	bw.buf = append(bw.buf, x...)
}

func (bw *BinWriterDefault) WriteChunks(data []byte, chunkSize, flushThreshold int) error {
	dlen := len(data)
	nchunks := dlen / chunkSize
	if dlen%chunkSize != 0 {
		nchunks++
	}
	bw.WriteUInt32(uint32(dlen))
	bw.WriteUInt32(uint32(nchunks))
	for n := 0; n < dlen; n += chunkSize {
		e := min(n+chunkSize, dlen)
		bw.WriteUInt32(uint32(e - n))
		bw.WriteBytes(data[n:e]...)
		if flushThreshold > 0 && n > flushThreshold {
			if _, err := bw.Flush(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (bw *BinWriterDefault) WriteFrom(r io.Reader) (int, error) {
	x := len(bw.buf)
	n, err := r.Read(bw.buf[x:cap(bw.buf)])
	if err != nil {
		return n, err
	}
	bw.buf = bw.buf[:x+n]
	return n, nil
}

func (bw *BinWriterDefault) FinishUnit() {
	bw.buf = append(bw.buf, UnitSeparator)
}

func (bw *BinWriterDefault) Flush() (n int, err error) {
	if n, err = bw.wr.Write(bw.buf); err == nil || n == len(bw.buf) {
		bw.Reset()
	} else if n > 0 {
		bw.buf = bw.buf[n:]
	}
	return
}

func (bw *BinWriterDefault) Truncate(pos int) {
	bw.buf = bw.buf[:pos]
}

func (bw *BinWriterDefault) Slice(beg, end int) []byte {
	return bw.buf[beg:end]
}
