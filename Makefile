CLUSTER := skycast
OVERLAY := deploy/overlays/kind
DATA_DIR := $(abspath .data)

.PHONY: up down

up:
	mkdir -p "$(DATA_DIR)/config" "$(DATA_DIR)/media"
	@if ! kind get clusters 2>/dev/null | grep -qx '$(CLUSTER)'; then \
		sed 's|@DATA_DIR@|$(DATA_DIR)|' $(OVERLAY)/cluster.yaml | kind create cluster --name $(CLUSTER) --config -; \
	fi
	kubectl apply -k $(OVERLAY)
	kubectl -n media wait --for=condition=Available deployment --all --timeout=20m

down:
	kind delete cluster --name $(CLUSTER)
