package agent

// codexModelsFile is the model list Codex reads from model_catalog_json
// when this build is the provider. A relay build never writes a file whose
// name says magpie. Stock magpie keeps the name Codex installs already have.
func codexModelsFile() string {
	if magpieID == "magpie" {
		return "magpie-models.json"
	}
	return "relay-launcher-models.json"
}

// codexDesktopModelsFile is the list beside a ChatGPT sign-in.
func codexDesktopModelsFile() string {
	if magpieID == "magpie" {
		return "magpie-desktop-models.json"
	}
	return "relay-launcher-desktop-models.json"
}
