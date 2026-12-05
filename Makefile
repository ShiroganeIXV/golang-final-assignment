.PHONY: migrate-seed run grpc-client test test-race proto frontend-dev frontend-build e2e

migrate-seed:
	cd backend && go run ./cmd/seed

run:
	cd backend && go run ./cmd/server

grpc-client:
	cd backend && go run ./cmd/grpc-client -q "harry potter"

test:
	cd backend && go test ./...

test-race:
	cd backend && go test -race ./...

proto:
	cd backend && protoc --go_out=. --go_opt=module=sachviet --go-grpc_out=. --go-grpc_opt=module=sachviet proto/bookstore/v1/bookstore.proto

frontend-dev:
	cd frontend && npm install && npm run dev

frontend-build:
	cd frontend && npm run build

e2e:
	cd frontend && npx playwright test
