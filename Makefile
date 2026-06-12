# Docker 镜像仓库地址 (修改为你的实际仓库地址)
REGISTRY ?= ghcr.io/your-org
TAG ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "latest")

# 镜像名称
API_IMAGE    := $(REGISTRY)/sfexpress-api
RPC_IMAGE    := $(REGISTRY)/sfexpress-rpc
WEB_IMAGE    := $(REGISTRY)/sfexpress-web

# K8s 命名空间
NAMESPACE ?= sfexpress

.PHONY: all build-api build-rpc build-web build push push-api push-rpc push-web deploy help

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

all: build ## 构建所有镜像

# ========== 构建 ==========

build-api: ## 构建 API 镜像
	docker build -t $(API_IMAGE):$(TAG) -f courier/api/Dockerfile courier/

build-rpc: ## 构建 RPC 镜像
	docker build -t $(RPC_IMAGE):$(TAG) -f courier/rpc/Dockerfile courier/

build-web: ## 构建前端 H5 镜像
	docker build -t $(WEB_IMAGE):$(TAG) -f courier-app/Dockerfile courier-app/

build: build-api build-rpc build-web ## 构建所有镜像

# ========== 推送 ==========

push-api: build-api ## 推送 API 镜像
	docker push $(API_IMAGE):$(TAG)

push-rpc: build-rpc ## 推送 RPC 镜像
	docker push $(RPC_IMAGE):$(TAG)

push-web: build-web ## 推送前端镜像
	docker push $(WEB_IMAGE):$(TAG)

push: push-api push-rpc push-web ## 推送所有镜像

# ========== 部署 ==========

deploy: ## 部署到 K8s
	cd k8s && \
		kubectl apply -f namespace.yaml && \
		kubectl apply -f . && \
		kubectl set image deployment/courier-api courier-api=$(API_IMAGE):$(TAG) -n $(NAMESPACE) && \
		kubectl set image deployment/courier-rpc courier-rpc=$(RPC_IMAGE):$(TAG) -n $(NAMESPACE) && \
		kubectl set image deployment/courier-web courier-web=$(WEB_IMAGE):$(TAG) -n $(NAMESPACE)

deploy-env: ## 仅部署配置 (Secret/ConfigMap)
	kubectl apply -f k8s/namespace.yaml
	kubectl apply -f k8s/configmap.yaml
	kubectl apply -f k8s/secret.yaml

restart: ## 重启所有部署
	kubectl rollout restart deployment -n $(NAMESPACE)

status: ## 查看部署状态
	kubectl get pods,svc -n $(NAMESPACE)

logs-api: ## 查看 API 日志
	kubectl logs -f deployment/courier-api -n $(NAMESPACE)

logs-rpc: ## 查看 RPC 日志
	kubectl logs -f deployment/courier-rpc -n $(NAMESPACE)
