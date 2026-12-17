.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1124-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1124 demo
grafico:
	./bin/ara1124 grafico assets/grafico.svg
serve:
	./bin/ara1124 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1124 grafico /tmp/ara1124-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1124-grafico-check.svg
	./bin/ara1124 demo > /dev/null
	./bin/ara1124 plan exemplo/plano.json > /dev/null
clean:
	rm -f bin/.ara1124-bin
