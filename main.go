package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"uuid"
)

type test [][2]int

var (
	test1 = test{{1, 2}}
	test2 = test{{3, 4}, {5, 7}}
	test3 = test{{8, 9}, {10, 12}, {13, 15}}
)

func main() {
	log.Println("[main] starting")
	tt := []test{test3, test1, test2}

	sausageID := "ssg_test"

	conn := NewUDPConnection()

	chief := NewChief()
	manager := chief.BindManager(sausageID)
	go manager.Work()
	go func() {
		err := conn.Listen(chief.GetHandler())
		if err != nil {
			panic(err)
		}
	}()

	for _, t := range tt {
		go func() {
			client := NewClient("cl_" + uuid.NewV7().String())
			for _, r := range t {
				err := client.Do(r[0], r[1], conn, sausageID)
				if err != nil {
					panic(err)
				}
				time.Sleep(10 * time.Millisecond)
			}
		}()
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	<-signals

	conn.Close()
	chief.Close()
	chief.PrintStats()

	log.Println("[main] terminated")
}
