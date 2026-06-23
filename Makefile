todo-cli:
	@mkdir -p bin
	go build -o bin/todo-cli ./todo-cli

weather-cli:
	@mkdir -p bin
	go build -o bin/weather-cli ./weather-cli

rest-api:
	@mkdir -p bin
	go build -o bin/rest-api ./rest-api

chat-app:
	@mkdir -p bin
	go build -o bin/chat-app ./chat-app

key-value-store:
	@mkdir -p bin
	go build -o bin/key-value-store ./key-value-store

microservice:
	@mkdir -p bin
	go build -o bin/microservice ./microservice

test:
	go test -race ./...

coverage:
	go test -cover ./...

clean:
	rm -rf bin

.PHONY: todo-cli weather-cli rest-api chat-app key-value-store microservice clean test coverage
