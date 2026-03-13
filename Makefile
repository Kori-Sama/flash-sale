APP_NAME := flash-sale

.PHONY: setup web-install go-test web-build go-build fmt run-gateway run-auth run-catalog run-seckill run-order run-payment minikube-build minikube-deploy

setup: web-install
	go mod tidy

web-install:
	cd web && npm install

go-test:
	go test ./...

web-build:
	cd web && npm run build

go-build:
	go build ./...

fmt:
	go fmt ./...
	cd web && npm run lint

run-gateway:
	go run ./services/gateway/cmd

run-auth:
	go run ./services/auth-service/cmd

run-catalog:
	go run ./services/catalog-service/cmd

run-seckill:
	go run ./services/seckill-service/cmd

run-order:
	go run ./services/order-service/cmd

run-payment:
	go run ./services/payment-service/cmd

minikube-build:
	./scripts/minikube-build.sh

minikube-deploy:
	./scripts/minikube-deploy.sh
