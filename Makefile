all: npm-install webpack tailwind compress-static-files convert-blog

DOCKER_COMPOSE_DEV = docker compose -f docker-compose.dev.yaml
npm-install:
	@echo "Installing npm packages..."
	@cd services/frontend/frontend && npm install
	@echo "npm packages installed!"

webpack:
	@echo "Running Webpack..."
	@cd services/frontend/frontend && npm run prod:webpack
	@echo "Webpack finished!"
	
tailwind:
	@echo "Compiling Tailwind CSS..."
	@cd services/frontend/frontend && npx @tailwindcss/cli -i ./src/css/style.css -o ./src/css/tailwind.css 
	@echo "Tailwind CSS compiled!"

compress-static-files:
	@echo "Compressing static files..."
	@gzip -k -f services/frontend/frontend/src/css/tailwind.css -c > services/frontend/frontend/public/tailwind.css.gz
	@gzip -k -f services/frontend/frontend/src/js/bundle.js -c > services/frontend/frontend/public/bundle.js.gz
	@gzip -k -f services/frontend/frontend/src/js/htmx.min.js -c > services/frontend/frontend/public/htmx.min.js.gz
	@gzip -k -f services/frontend/frontend/src/js/alpine.min.js -c > services/frontend/frontend/public/alpine.min.js.gz
	@echo "Static files compressed!"


connect-auth-db:
	$(DOCKER_COMPOSE_DEV) exec -it postgres-auth psql -U admin -d auth_db
connect-messaging-db:
	$(DOCKER_COMPOSE_DEV) exec -it postgres-messaging psql -U admin -d messaging_db

dev:
	@echo "Running Tailwind CSS..."
	@cd services/frontend/frontend && npx @tailwindcss/cli -i ./src/css/style.css -o ./src/css/tailwind.css --watch
	@echo "Tailwind CSS running!"
