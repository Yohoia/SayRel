package history

func normalizeStatus(value string) string {
	switch value {
	case "failed":
		return StatusFailed
	case "cancelled":
		return StatusCancelled
	default:
		return value
	}
}

func normalizeMode(value string) string {
	switch value {
	case "ask_anything":
		return "voice_command"
	case "translation":
		return "voice_translation"
	default:
		return value
	}
}
