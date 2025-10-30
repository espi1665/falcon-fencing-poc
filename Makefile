.PHONY: swagger-code-gen run test int_test docker-build docker-dev docker-run docker-compose docker-compose-down docker-exec docker-logs fmt imports kafka-topics list-kafka-topics kafka-clean

swagger-code-gen:
	$(info ******** genereating go code from swagger.yaml ********)
	oapi-codegen -old-config-style -generate spec,gin -exclude-tags="skipcodegen" -o api/api.gen.go -package api swagger.yaml
	oapi-codegen -old-config-style -generate types  -o api/types.gen.go -package api swagger.yaml
	go mod tidy
	go mod vendor
	cp swagger.yaml swaggerui/

run:
	$(MAKE) fmt && go run main.go

test: ## Run tests
	@echo "🧪 Running tests..."
	@go test -coverprofile=coverage.out -coverpkg=./internal/projects,./internal/retailers,./handlers ./internal/... ./handlers/...
	@echo "📊 Package Coverage:"
	@go test -cover ./internal/projects/ | grep coverage | sed 's/ok.*coverage: /  internal\/projects: /'
	@go test -cover ./internal/retailers/ | grep coverage | sed 's/ok.*coverage: /  internal\/retailers: /'
	@go test -cover ./handlers/ | grep coverage | sed 's/ok.*coverage: /  handlers: /'
	@echo "📈 Total Coverage:"
	@go tool cover -func=coverage.out | tail -1

int_test:
	go test ./int_test -v -count=1 | grep -E "(---|PASS|FAIL|ok)"

docker-build:
	nerdctl build -t falcon-fencing-poc:latest .

docker-dev:
	nerdctl build --file Dockerfile.dev -t falcon-fencing-poc:latest .

docker-run:
	nerdctl run  -p 8000:8000 falcon-fencing-poc:latest

docker-compose:
	@if [ ! -f .env ]; then \
		echo "ERROR: .env file not found!"; \
		exit 1; \
	fi; \
	echo "🚀 Starting falcon-fencing services..."; \
	nerdctl compose --env-file ./.env up -d; \
	echo "⏳ Waiting for database to be ready..."; \
	timeout=60; \
	while [ $$timeout -gt 0 ]; do \
		if nerdctl exec falcon-fencing-db pg_isready -U postgres >/dev/null 2>&1; then \
			echo "✅ Database is ready!"; \
			break; \
		fi; \
		echo "Database not ready, waiting... ($$timeout seconds left)"; \
		sleep 2; \
		timeout=$$((timeout-2)); \
	done; \
	if [ $$timeout -le 0 ]; then \
		echo "❌ ERROR: Database failed to start within 60 seconds"; \
		exit 1; \
	fi; \
	echo "⏳ Waiting for Kafka to be ready..."; \
	timeout=60; \
	while [ $$timeout -gt 0 ]; do \
		if nerdctl exec falcon-fencing-kafka-broker kafka-topics --list --bootstrap-server localhost:29092 >/dev/null 2>&1; then \
			echo "✅ Kafka is ready!"; \
			break; \
		fi; \
		echo "Kafka not ready, waiting... ($$timeout seconds left)"; \
		sleep 2; \
		timeout=$$((timeout-2)); \
	done; \
	if [ $$timeout -le 0 ]; then \
		echo "❌ ERROR: Kafka failed to start within 60 seconds"; \
		exit 1; \
	fi; \
	$(MAKE) kafka-topics; \
	echo "🎉 Falcon Fencing cluster is ready!" 

# Create Kafka topics for falcon-fencing
kafka-topics:
	@echo "📊 Creating Kafka topics for falcon-fencing..."
	@echo "Creating topic 'materials-pricing-updated'..."
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --create --if-not-exists --topic materials-pricing-updated --bootstrap-server localhost:29092 --partitions 3 --replication-factor 1 || echo "⚠️  Topic may already exist"
	@echo "Creating topic 'inventory-alerts'..."
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --create --if-not-exists --topic inventory-alerts --bootstrap-server localhost:29092 --partitions 1 --replication-factor 1 || echo "⚠️  Topic may already exist"
	@echo "Creating topic 'project-events'..."
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --create --if-not-exists --topic project-events --bootstrap-server localhost:29092 --partitions 2 --replication-factor 1 || echo "⚠️  Topic may already exist"
	@echo "Creating topic 'estimate-calculations'..."
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --create --if-not-exists --topic estimate-calculations --bootstrap-server localhost:29092 --partitions 2 --replication-factor 1 || echo "⚠️  Topic may already exist"
	@echo "📋 Listing all topics:"
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --list --bootstrap-server localhost:29092
	@echo "✅ Kafka topics created successfully!"

list-kafka-topics:
	@echo "📋 Listing all Kafka topics:"
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --list --bootstrap-server localhost:29092

kafka-clean:
	@echo "🧹 Cleaning up Kafka topics..."
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --delete --topic materials-pricing-updated --bootstrap-server localhost:29092 2>/dev/null || echo "Topic materials-pricing-updated not found"
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --delete --topic inventory-alerts --bootstrap-server localhost:29092 2>/dev/null || echo "Topic inventory-alerts not found"
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --delete --topic project-events --bootstrap-server localhost:29092 2>/dev/null || echo "Topic project-events not found"
	@nerdctl exec falcon-fencing-kafka-broker kafka-topics --delete --topic estimate-calculations --bootstrap-server localhost:29092 2>/dev/null || echo "Topic estimate-calculations not found"
	@echo "✅ Kafka topics cleaned up!"

docker-compose-down:
	nerdctl compose down;

# - docker-exec: Opens a psql shell in the running database container using docker/nerdctl.
docker-exec:
	nerdctl exec -it falcon-fencing-db psql -U postgres;

docker-logs:
	nerdctl logs --tail 50 --follow --timestamps imp-inc-db-service-db-1;

fmt:
	go fmt $(go list ./... | grep -v /vendor/)

imports:
	chmod 755 ./build.sh
	./build.sh