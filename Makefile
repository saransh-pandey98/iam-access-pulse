revendor:
	@go mod tidy -v
	@go mod vendor -v
	@go mod verify

PORT ?= 6767

# ============================================
# Access Pulse - IAM Analysis Dashboard
# ============================================

.PHONY: demo
demo:
	@echo "============================================"
	@echo "  Access Pulse - IAM Analysis Dashboard"
	@echo "  Starting in DEMO mode (mock data)"
	@echo "============================================"
	@echo "Dashboard: http://localhost:$(PORT)"
	@echo ""
	@go run services/main.go -mode=demo -port=$(PORT)

.PHONY: dashboard
dashboard:
	@go run services/main.go -mode=server -port=$(PORT)

.PHONY: build-dashboard
build-dashboard:
	@go build -ldflags $(GOLDFLAGS) -o bin/access-pulse $(REPO_PATH)/services/cmd/dashboard