package main

import (
	"bytes"
	"errors"
	"net"
	"sync/atomic"
)

type UDPConnection struct {
	conn   atomic.Pointer[net.UDPConn]
	buf    []byte
	closed atomic.Bool

	Logging
}

const udpPortDefault = ":8080"

func NewUDPConnection() Connection {
	return &UDPConnection{
		buf: make([]byte, MaxMessageSize),
	}
}

func (c *UDPConnection) Listen(handler func([]byte)) error {
	if c.closed.Load() {
		return errors.New("connection closed")
	}
	addr, err := net.ResolveUDPAddr("udp", "localhost"+udpPortDefault)
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	prevConn := c.conn.Swap(conn)
	if prevConn != nil {
		_ = prevConn.Close()
	}
	for {
		clear(c.buf)
		n, addr, err := conn.ReadFrom(c.buf)
		if err != nil {
			if c.closed.Load() {
				return nil
			}
			c.LogColored(Red, "Error read: %s", err)
			continue
		}
		c.LogColored(Gray, "Received package, size:", n, addr.String())
		go handler(bytes.Clone(c.buf[:n]))
	}
}

func (c *UDPConnection) Send(bytes []byte) error {
	addr, err := net.ResolveUDPAddr("udp", "localhost"+udpPortDefault)
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()

	if _, err = conn.Write(bytes); err != nil {
		return err
	}

	return nil
}

func (c *UDPConnection) Close() {
	conn := c.conn.Swap(nil)
	if conn != nil {
		_ = conn.Close()
	}
	c.closed.Store(true)
	c.LogColored(Gray, "Closed")
}
