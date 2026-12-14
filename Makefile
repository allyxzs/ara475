.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara475-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara475 demo

grafico:
	./bin/ara475 grafico assets/grafico.svg

serve:
	./bin/ara475 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara475 grafico /tmp/ara475-grafico-check.svg
	diff assets/grafico.svg /tmp/ara475-grafico-check.svg
	./bin/ara475 demo > /dev/null

clean:
	rm -f bin/.ara475-bin
