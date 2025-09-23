REPO?=messaging-app
TAG?=latest

DOCKER_COMPOSE_DEV = docker compose -f docker-compose.dev.yaml

build:
	@echo "Building images..."
	docker build -t $(REPO)/auth:$(TAG) services/auth
	docker build -t $(REPO)/messaging:$(TAG) services/messaging
	docker build -t $(REPO)/migrations:$(TAG) migrations

push:
	@echo "Pushing images..."
	docker push $(REPO)/auth:$(TAG)
	docker push $(REPO)/messaging:$(TAG)
	docker push $(REPO)/migrations:$(TAG)

load-minikube:
	@echo "Loading images into minikube..."
	minikube image load $(REPO)/auth:$(TAG)
	minikube image load $(REPO)/messaging:$(TAG)
	minikube image load $(REPO)/migrations:$(TAG)

deploy-dev:
	kubectl apply -k k8s/overlays/dev

deploy-prod:
	kubectl apply -k k8s/overlays/prod

logs:
	kubectl -n messaging-demo logs -l app=messaging -f

connect-db:
	$(DOCKER_COMPOSE_DEV) exec -it postgres psql -U admin -d backend

dev:
	@echo "Running Tailwind CSS..."
	@cd services/frontend/frontend && npx @tailwindcss/cli -i ./src/css/style.css -o ./src/css/tailwind.css --watch
	@echo "Tailwind CSS running!"
