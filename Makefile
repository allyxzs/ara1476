.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1476-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1476 demo
grafico:
	./bin/ara1476 grafico assets/grafico.svg
serve:
	./bin/ara1476 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1476 grafico /tmp/ara1476-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1476-grafico-check.svg
	./bin/ara1476 demo > /dev/null
	./bin/ara1476 map exemplo/points.json > /dev/null
clean:
	rm -f bin/.ara1476-bin
