run:
	go build -o resch.bin .
	./resch.bin

run-race:
	go build -race -o resch.bin .
	./resch.bin
