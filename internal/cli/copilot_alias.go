package cli

func copilotAgentName(name string) string {
	if name == "copilot-cli" {
		return "copilot"
	}
	return name
}
