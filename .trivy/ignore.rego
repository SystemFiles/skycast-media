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
