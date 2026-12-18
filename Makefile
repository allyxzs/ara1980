.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1980-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1980 demo
grafico:
	./bin/ara1980 grafico assets/grafico.svg
serve:
	./bin/ara1980 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1980 grafico /tmp/ara1980-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1980-grafico-check.svg
	./bin/ara1980 demo > /dev/null
	./bin/ara1980 harvest exemplo/harvest.json > /dev/null
clean:
	rm -f bin/.ara1980-bin
