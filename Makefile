.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1868-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1868 demo
grafico:
	./bin/ara1868 grafico assets/grafico.svg
serve:
	./bin/ara1868 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1868 grafico /tmp/ara1868-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1868-grafico-check.svg
	./bin/ara1868 demo > /dev/null
	./bin/ara1868 rank exemplo/dados.json > /dev/null
clean:
	rm -f bin/.ara1868-bin
