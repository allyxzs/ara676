.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara676-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara676 demo

grafico:
	./bin/ara676 grafico assets/grafico.svg

serve:
	./bin/ara676 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara676 grafico /tmp/ara676-grafico-check.svg
	diff assets/grafico.svg /tmp/ara676-grafico-check.svg
	./bin/ara676 demo > /dev/null
	./bin/ara676 replicar exemplo/mudancas-exemplo.json > /dev/null
	./bin/ara676 replay exemplo/mudancas-exemplo.json --ate 7 > /dev/null

clean:
	rm -f bin/.ara676-bin
