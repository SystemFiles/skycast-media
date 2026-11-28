CONTEXT := kind-skycast-media
API_KEYS := local/kind/api-keys.env

.PHONY: up down

up: $(API_KEYS)
	mkdir -p .data/usenet/incomplete .data/usenet/complete/tv .data/usenet/complete/movies .data/media/tv .data/media/movies
	kind get clusters | grep -qx skycast-media || kind create cluster --name skycast-media --config local/kind/cluster.yaml
	helm upgrade --install cloudnative-pg cloudnative-pg --repo https://cloudnative-pg.github.io/charts --version 0.29.2 \
		--kube-context $(CONTEXT) --namespace cnpg-system --create-namespace --wait
	kubectl --context $(CONTEXT) apply -k local/kind
	kubectl --context $(CONTEXT) -n skycast-media wait --for=condition=Available deployment --all --timeout=15m

$(API_KEYS):
	for key in SONARR__AUTH__APIKEY RADARR__AUTH__APIKEY PROWLARR__AUTH__APIKEY SABNZBD__API_KEY RECYCLARR_API_KEY; do \
		echo "$$key=$$(openssl rand -hex 16)"; \
	done > $@

down:
	kind delete cluster --name skycast-media
