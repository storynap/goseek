fmt:
	gofmt -w .

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

tidy:
	go mod tidy

check: fmt test
