.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2080-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2080 demo
grafico:
	./bin/ara2080 grafico assets/grafico.svg
serve:
	./bin/ara2080 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2080 grafico /tmp/ara2080-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2080-grafico-check.svg
	./bin/ara2080 demo > /dev/null
	./bin/ara2080 scenario exemplo/asteroids.json > /dev/null
clean:
	rm -f bin/.ara2080-bin
