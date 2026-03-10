BINARY_NAME=hop
INSTALL_DIR=$(HOME)/bin

run:
	go run main.go

build:
	go build -o $(BINARY_NAME) main.go

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)
