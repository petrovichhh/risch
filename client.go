package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"resch/format"
)

type Client struct {
	ID string
}

func NewClient(id string) Client {
	return Client{
		ID: id,
	}
}

func (c *Client) Do(begin, end int, conn Connection, sausageID string) error {
	packageBuff := make([]byte, 0, MaxMessageSize)
	bw := format.NewBinWriter(nil)
	for i := begin; i <= end; i++ {
		b, err := readData(fmt.Sprintf("test_data/%d", i))
		if err != nil {
			return err
		}
		msg := Message{
			FormatVersion: MessageHeaderVersionFormat,
			ClientID:      c.ID,
			SausageID:     sausageID,
			MessageID:     fmt.Sprintf("msg-%d", i),
			PayloadType:   PayloadTypeRaw,
			PayloadData:   b,
		}
		bw.Reset()
		msg.Marshal(bw)
		if bw.Len()+len(packageBuff) > MaxMessageSize {
			err = sendPackage(conn, packageBuff)
			if err != nil {
				return err
			}
			packageBuff = packageBuff[:0]
		}
		packageBuff = append(packageBuff, bw.Bytes()...)
	}
	if len(packageBuff) > 0 {
		err := sendPackage(conn, packageBuff)
		if err != nil {
			return err
		}
	}
	return nil
}

func sendPackage(conn Connection, data []byte) error {
	if len(data) == 0 {
		return errors.New("empty data to send")
	}
	if len(data) > MaxMessageSize {
		return errors.New("message too large")
	}
	err := conn.Send(bytes.Clone(data))
	if err != nil {
		return err
	}
	return nil
}

func readData(sourceFile string) ([]byte, error) {
	f, err := os.Open(sourceFile)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	return io.ReadAll(f)
}
