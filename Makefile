.PHONY: up down logs prod-up test ios

# Start the local backend + MongoDB sandbox with 1 command
up:
	docker compose up --build

up-d:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f server

prod-up:
	docker compose -f docker-compose.prod.yaml up --build

test:
	cd server && go test -v ./...

# Open the iOS SwiftUI project in Xcode
ios:
	open client/Balance.xcodeproj
