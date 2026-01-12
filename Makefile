IMAGE ?= ghcr.io/obsidian-bazaar/market-controller:latest

.PHONY: build docker-build docker-push

build:
	cd controllers/market-controller && go build -o bin/market-controller ./main.go

docker-build:
	cd controllers/market-controller && docker build -t $(IMAGE) .

docker-push:
	docker push $(IMAGE)
