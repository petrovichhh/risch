package main

import (
	"errors"
	"fmt"
	"resch/format"
	"strconv"
	"sync"
	"time"
)

type MessageState uint

const (
	MessageStateUnknown         MessageState = 0
	MessageStateProcessing      MessageState = 1
	MessageStateCommited        MessageState = 2
	MessageStateCommitedAndSync MessageState = 3
)

func (s MessageState) String() string {
	switch s {
	case MessageStateProcessing:
		return "Processing"
	case MessageStateCommited:
		return "Commited"
	case MessageStateCommitedAndSync:
		return "CommitedAndSync"
	default:
		return "Unknown " + strconv.Itoa(int(s))
	}
}

type MessageUpdate interface {
	UpdateMessage(msgID MessageID, msgState MessageState)
}

type Chief struct {
	messages     map[MessageID]MessageState
	messagesLock sync.RWMutex

	managers    map[SausageID]*SausageManager
	managerLock sync.RWMutex

	bucketStore *BucketStore

	Logging
}

func NewChief() *Chief {
	c := &Chief{
		messages:    make(map[MessageID]MessageState),
		managers:    make(map[SausageID]*SausageManager),
		bucketStore: NewBucketStore(),
	}
	c.SetLabel("chief", 0)
	return c
}

const MergeThreshold = 1024

func (c *Chief) BindManager(sausageID SausageID) *SausageManager {
	c.managerLock.Lock()
	defer c.managerLock.Unlock()
	m, ok := c.managers[sausageID]
	if ok {
		return m
	}
	m = NewSausageManager(MergeThreshold,
		fmt.Sprintf("storage_data/%s_%d.txt", sausageID, time.Now().UnixMilli()),
		c.bucketStore,
		c,
	)
	c.managers[sausageID] = m
	return m
}

func (c *Chief) GetHandler() func(data []byte) {
	return func(data []byte) {
		err := c.processMessage(data)
		if err != nil {
			c.LogColored(Red, "package process error:", err.Error())
		}
	}
}

func (c *Chief) Close() {
	c.managerLock.RLock()
	defer c.managerLock.RUnlock()

	for _, m := range c.managers {
		m.Close()
	}
}

func (c *Chief) PrintStats() {
	c.LogColored(Green, "S......T......A......T")
	c.LogColored(Green, "Free buckets:", c.bucketStore.Len())
	c.managerLock.RLock()
	c.LogColored(Green, "...Managers:", len(c.managers))
	i := 0
	for _, m := range c.managers {
		if i > 0 {
			c.Log("\t", "---")
		}
		c.LogColored(Green, "\t", m.label, "stuff size:", m.totalStuffSize.Load())
		c.LogColored(Green, "\t", m.label, "buckets to merge:", len(m.bucketsToMerge))
		i++
	}
	c.managerLock.RUnlock()
	c.messagesLock.RLock()
	c.LogColored(Green, "...Messages:", len(c.messages))
	for m, s := range c.messages {
		c.LogColored(Green, "\t", m, s.String())
	}
	c.messagesLock.RUnlock()
}

func (c *Chief) UpdateMessage(msgID MessageID, msgState MessageState) {
	c.messagesLock.Lock()
	c.messages[msgID] = msgState
	c.messagesLock.Unlock()
	c.LogColored(Cyan, "Message updated:", msgID, msgState.String())
}

func (c *Chief) getManager(sausageID SausageID) *SausageManager {
	c.managerLock.RLock()
	defer c.managerLock.RUnlock()

	return c.managers[sausageID]
}

func (c *Chief) processMessage(data []byte) error {
	br := format.NewBinReader(data)
	for !br.CheckEof() {
		msg := Message{}
		err := msg.Unmarshal(br)
		if err != nil {
			return err
		}
		err = validateMessage(msg)
		if err != nil {
			c.LogColored(Red, "Message validation error:", err.Error(), msg.SausageID, msg.MessageID)
			continue
		}
		manager := c.getManager(msg.SausageID)
		if manager == nil {
			c.LogColored(Red, "Manager not found.", msg.SausageID, msg.MessageID)
			continue
		}
		err = manager.AddStuff(msg)
		if err != nil {
			c.LogColored(Red, "Failed to add message.", msg.SausageID, msg.MessageID)
			continue
		}
		c.UpdateMessage(msg.MessageID, MessageStateProcessing)
	}

	return nil
}

func validateMessage(msg Message) error {
	if msg.FormatVersion != MessageHeaderVersionFormat {
		return errors.New("invalid format version")
	}
	if len(msg.ClientID) == 0 {
		return errors.New("invalid client id")
	}
	if len(msg.SausageID) == 0 {
		return errors.New("invalid sausage id")
	}
	if len(msg.MessageID) == 0 {
		return errors.New("invalid message id")
	}
	if msg.PayloadType != PayloadTypeRaw {
		return errors.New("invalid payload type")
	}
	if len(msg.PayloadData) == 0 {
		return errors.New("empty payload data")
	}
	return nil
}
