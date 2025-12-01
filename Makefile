.PHONY: clean

all:
	go build -o http-server ./http/server
	go build -o http-client ./http/client
	go build -o ws-server ./websocket/server
	go build -o ws-client ./websocket/client

clean:
	-rm http-server http-client ws-server ws-client
