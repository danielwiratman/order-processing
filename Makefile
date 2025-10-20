build:
	mkdir -p bin
	go build -o bin/order-processing cmd/order-processing/main.go 

run: build
	./bin/order-processing
