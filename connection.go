package main

type Connection interface {
	Listen(handler func([]byte)) error
	Send([]byte) error
	Close()
}

type MockConnection struct {
	channel chan []byte

	Logging
}

func NewMockConnection() *MockConnection {
	c := &MockConnection{
		channel: make(chan []byte, 100),
	}
	c.SetLabel("connection", 0)

	return c
}

func (c *MockConnection) Send(data []byte) error {
	c.channel <- data
	return nil
}

func (c *MockConnection) Listen(handler func([]byte)) error {
	for {
		select {
		case pack, ok := <-c.channel:
			if !ok {
				c.LogColored(Gray, "Closed")
				return nil
			}
			c.LogColored(Gray, "Received package, size:", len(pack))
			go handler(pack)
		}
	}
}

func (c *MockConnection) Close() {
	close(c.channel)
}
