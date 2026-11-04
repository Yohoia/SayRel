package providers

import "context"

// RefineRequest mirrors the subset of RefineRequest the first version uses.
type RefineRequest struct {
	Transcript      string
	Mode            string
	Language        string
	Languages       []string
	Dictionary      []string
	Context         *ContextSnapshot
	Instructions    string
	PolishLevel     string // raw | light | strong
	WritingStyle    string // neutral | formal | casual | concise
	AutoPunctuation *bool
}

// Refine mirrors refineProfile: a two-message openai-chat completion.
func Refine(ctx context.Context, p Profile, model string, req RefineRequest) (string, error) {
	purpose := "general"
	if req.Mode == "voice_transcript" {
		purpose = "dictation"
	}
	messages := []ChatMessage{
		{Role: "system", Content: buildRefinementSystemPrompt(req)},
		{Role: "user", Content: buildRefinementUserPrompt(req)},
	}
	return CompleteChat(ctx, p, model, messages, purpose)
}
