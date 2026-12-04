package trivy

import rego.v1

# These images write to their root filesystem (s6 init, app runtime files), so it can't be read-only.
ignore if {
	input.ID == "KSV-0014"
	input.Message in {
		"Container 'bootstrap' of Deployment 'plex' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'plex' of Deployment 'plex' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'prowlarr' of Deployment 'prowlarr' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'radarr' of Deployment 'radarr' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'recyclarr' of Deployment 'recyclarr' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'sabnzbd' of Deployment 'sabnzbd' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'seerr' of Deployment 'seerr' should set 'securityContext.readOnlyRootFilesystem' to true",
		"Container 'sonarr' of Deployment 'sonarr' should set 'securityContext.readOnlyRootFilesystem' to true",
	}
}

# Tautulli's admin/admin login is deliberately not secret: oauth2-proxy and Keycloak are the gate.
ignore if {
	input.ID == "KSV-0109"
	regex.match(`^ConfigMap 'skycast-media-env-[a-z0-9]+' in 'skycast-media' namespace stores secrets in key\(s\) or value\(s\) '\{"TAUTULLI_ALLOW_PUBLIC_NO_PASSWORD", "TAUTULLI_HTTP_PASSWORD"\}'$`, input.Message)
}
