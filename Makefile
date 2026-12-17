.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1296-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1296 demo
grafico:
	./bin/ara1296 grafico assets/grafico.svg
serve:
	./bin/ara1296 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1296 grafico "$${TMPDIR:-/tmp}/ara1296-grafico-check.svg"
	diff assets/grafico.svg "$${TMPDIR:-/tmp}/ara1296-grafico-check.svg"
	./bin/ara1296 demo > /dev/null
	./bin/ara1296 diagnose exemplo/lojas.json > /dev/null
clean:
	rm -f bin/.ara1296-bin
