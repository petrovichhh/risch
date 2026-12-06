package main

import (
	"encoding/binary"
	"errors"
	"resch/format"
)

type Bucket struct {
	addr uint32
	size int
	buf  []byte

	DataKey string

	Logging
}

var (
	LimitExceededErr = errors.New("limit exceeded")
)

func (b *Bucket) WriteString(s string) error {
	if len(b.buf[b.size:]) < len(s)+1 {
		return LimitExceededErr
	}
	b.size += copy(b.buf[b.size:], s)
	b.buf[b.size+1] = format.VarSeparator
	b.size++
	return nil
}

func (b *Bucket) WriteU16(v uint16) error {
	if len(b.buf[b.size:]) < 2 {
		return LimitExceededErr
	}
	binary.BigEndian.PutUint16(b.buf[b.size:], v)
	b.size += 2
	return nil
}

func (b *Bucket) WriteBlob(v []byte) error {
	if len(b.buf[b.size:]) < len(v)+4 {
		return LimitExceededErr
	}
	binary.BigEndian.PutUint32(b.buf[b.size:], uint32(len(v)))
	b.size += 4
	b.size += copy(b.buf[b.size:], v)
	return nil
}

func (b *Bucket) Clear() {
	clear(b.buf)
	b.size = 0
	b.DataKey = ""
}

func initBucket(addr uint32, buf []byte, dataKey string) Bucket {
	b := Bucket{
		addr:    addr,
		buf:     buf,
		DataKey: dataKey,
	}
	b.SetLabel("bucket-"+dataKey, 3)
	return b
}

// BucketStore склад вёдер одинакового размера
type BucketStore struct {
	space     []byte
	freeStack *Stack[uint32]

	Logging
}

const (
	bucketSize   = MaxMessageSize
	bucketsCount = 500
)

func NewBucketStore() *BucketStore {
	bs := &BucketStore{
		space:     make([]byte, bucketSize*bucketsCount),
		freeStack: NewStack[uint32](bucketsCount),
	}
	for i := bucketsCount - 1; i >= 0; i-- {
		bs.freeStack.Push(uint32(i * bucketSize))
	}
	bs.SetLabel("bucket_store", 4)
	return bs
}

func (bs *BucketStore) GetFreeBucket(dataKey string) Bucket {
	addr, tailLen := bs.freeStack.Pop()
	if tailLen == -1 {
		panic("no more buckets") // TODO
	}
	if tailLen == 0 {
		panic("last bucket received") // TODO
	}
	bs.Log("pop bucket, addr:", addr, "free count:", tailLen)

	return initBucket(addr, bs.space[addr:addr+bucketSize], dataKey)
}

func (bs *BucketStore) Release(bucket Bucket) {
	bucket.Clear()
	bs.freeStack.Push(bucket.addr)
	bs.Log(bucket.Label(), "pushed for free")
}

func (bs *BucketStore) Len() int {
	return bs.freeStack.Len()
}
