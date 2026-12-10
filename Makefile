.PHONY: up down

up:
	docker compose up -d --wait

down:
	docker compose down -v

run-%:
	go build -o bin/$* ./cmd/$*
	exec bin/$*
