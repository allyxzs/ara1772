.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1772-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1772 demo
grafico:
	./bin/ara1772 grafico assets/grafico.svg
serve:
	./bin/ara1772 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1772 grafico /tmp/ara1772-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1772-grafico-check.svg
	./bin/ara1772 demo > /dev/null
	./bin/ara1772 analyze exemplo/practice.json > /dev/null
clean:
	rm -f bin/.ara1772-bin
