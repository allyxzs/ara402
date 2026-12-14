.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara402 demo

grafico:
	./bin/ara402 grafico

serve:
	./bin/ara402 serve
