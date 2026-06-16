.PHONY: test bench-template bench-pdf bench-all gotenberg-up gotenberg-down

test:
	go test ./...

bench-template:
	go test -run='^$$' -bench='^BenchmarkRenderHTML$$' -benchmem -count=3

bench-pdf:
	go test -run='^$$' -bench='^BenchmarkGeneratePDF$$' -benchmem -benchtime=5x -count=3

bench-all:
	go test -run='^$$' -bench=. -benchmem -benchtime=5x -count=3

gotenberg-up:
	docker compose up -d gotenberg

gotenberg-down:
	docker compose down
