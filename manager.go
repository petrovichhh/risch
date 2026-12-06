package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type SausageManager struct {
	bucketStore    *BucketStore
	messageUpdater MessageUpdate

	totalStuffSize     atomic.Int32
	mergeSizeThreshold int32

	bucketsToMerge []Bucket // список вёдер для пресса сосиски
	muxMerge       sync.RWMutex
	writer         *os.File

	Logging
}

func NewSausageManager(
	mergeThreshold int32,
	sausageFilePath string,
	bucketStore *BucketStore,
	messageUpdater MessageUpdate,
) *SausageManager {
	s := &SausageManager{
		mergeSizeThreshold: mergeThreshold,
		bucketStore:        bucketStore,
		messageUpdater:     messageUpdater,
	}
	s.SetLabel("manager", 1)
	s.init(sausageFilePath)
	return s
}

func (sm *SausageManager) init(sausageFilePath string) {
	var err error
	sm.writer, err = os.Create(sausageFilePath)
	if err != nil {
		panic(err)
	}
	sm.Log("init sausage manager, file:", sm.writer.Name())
}

func (sm *SausageManager) Close() {
	if sm.writer != nil {
		err := sm.writer.Sync()
		if err != nil {
			panic(err)
		}
		err = sm.writer.Close()
		if err != nil {
			panic(err)
		}
	}
}

const mergeTimeThresholdMs = 1000

func (sm *SausageManager) Work() {
	var (
		lastMerged int64
	)
	for {
		css := sm.totalStuffSize.Load()
		if css < 0 {
			panic("invalid stuff size: " + fmt.Sprint(css))
		}
		sinceLastMerged := time.Now().UnixMilli() - lastMerged
		if css >= sm.mergeSizeThreshold ||
			(sinceLastMerged > mergeTimeThresholdMs && css > 0) {
			sm.LogColored(Magenta, "triggered merge, size:", css)
			sm.merge()
			lastMerged = time.Now().UnixMilli()
		}
		time.Sleep(time.Microsecond)
	}
}

func (sm *SausageManager) merge() {
	sm.muxMerge.Lock()
	buckets := sm.bucketsToMerge
	sm.muxMerge.Unlock()
	if len(buckets) == 0 {
		sm.LogColored(Yellow, "no stuff to merge")
		return
	}
	sm.Log("merging stuff, buckets:", len(buckets))
	x := 0
	total := 0
	for _, bucket := range buckets {
		n, err := sm.writer.Write(bucket.buf[:bucket.size])
		if err != nil {
			sm.LogColored(Red, bucket.Label(), "write error:", err)
			break
		}
		sm.Log(bucket.Label(), "stuff written, size:", n, "stuff_size:", bucket.size)
		x++
		total += n
	}
	state := MessageStateCommitedAndSync
	err := sm.writer.Sync()
	if err != nil {
		sm.LogColored(Red, "sync error:", err, "written buckets count:", len(buckets[:x]), "total:", total)
		state = MessageStateCommited
	}
	for _, bucket := range buckets[:x] {
		sm.messageUpdater.UpdateMessage(bucket.DataKey, state)
		sm.bucketStore.Release(bucket)
	}
	sm.totalStuffSize.Add(int32(-total))
	sm.muxMerge.Lock()
	n := copy(sm.bucketsToMerge, sm.bucketsToMerge[x:])
	sm.bucketsToMerge = sm.bucketsToMerge[:n]
	sm.muxMerge.Unlock()
	sm.LogColored(Magenta, "merge finished, count:", x, "size:", total,
		"\tremain:", n, "total stuff size:", sm.totalStuffSize.Load())
}

func (sm *SausageManager) AddStuff(msg Message) error {
	bucket := sm.bucketStore.GetFreeBucket(msg.MessageID)
	// serialize message payload
	err := bucket.WriteString(msg.MessageID)
	if err != nil {
		return err
	}
	err = bucket.WriteU16(msg.PayloadType)
	if err != nil {
		return err
	}
	err = bucket.WriteBlob(msg.PayloadData)
	if err != nil {
		return err
	}

	sm.muxMerge.Lock()
	sm.bucketsToMerge = append(sm.bucketsToMerge, bucket)
	sm.muxMerge.Unlock()
	x := sm.totalStuffSize.Add(int32(bucket.size))
	sm.Log("added message:", msg.MessageID, "size:", bucket.size, "total stuff size:", x)

	return nil
}
