# -> สร้างโปรแกรม
build:
	@go build -o bin/go-auth-clean-architect cmd/main.go
# -> รัน test
test:
	@go test -v ./...
# -> build + run
run: build
	@./bin/go-auth-clean-architect

migration:
	@migrate create -ext sql -dir cmd/migrate/migrations $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	@go run cmd/migrate/main.go up

migrate-down:
	@go run cmd/migrate/main.go down

