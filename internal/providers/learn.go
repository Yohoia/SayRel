package providers

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// Direct LiquidType v0.2.0 HotwordLearner.prompt (MIT; THIRD_PARTY_NOTICES.md).
// No local semantic examples or extra classification instructions are added.
const HotwordLearningPrompt = `You compare two versions of the same passage. <before> is what a speech-to-text app typed into a text field. <after> is that passage after the user edited it by hand; it may also include text the user added around it.

Find where the user replaced a word or phrase with a proper noun, name, brand, product, or technical term that sounds the same or similar when spoken. That means speech recognition misheard it and the user fixed the spelling.

Each term must replace something that is in <before>. Never include a term that only appears in text the user added. Ignore everything else: rewording, added or deleted content, punctuation, grammar, and fixes to ordinary words.

Reply with only a JSON array of the corrected terms, written exactly as in <after>. Reply [] if there are none.

Examples
<before>我们用派普凯特搭一个语音 agent 吧。</before> <after>我们用 Pipecat 搭一个语音 agent 吧。</after> → ["Pipecat"]
<before>Let's ask Jason about the cloud code setup.</before> <after>Let's ask Jayson about the Claude Code setup, and the MCP server too.</after> → ["Jayson", "Claude Code"]
<before>明天下午三点开会。</before> <after>明天下午四点开会，记得带电脑。</after> → []
<before>这个做的不错</before> <after>这个做得不错！</after> → []`

// LearnHotwords reuses the selected writing provider's transport, with an
// independent prompt and deadline. No history, screen context or audio is sent.
func LearnHotwords(ctx context.Context, p Profile, model, before, after string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	text, err := CompleteChat(ctx, p, model, []ChatMessage{
		{Role: "system", Content: HotwordLearningPrompt},
		{Role: "user", Content: "<before>\n" + before + "\n</before>\n<after>\n" + after + "\n</after>"},
	}, "hotword-learning")
	if err != nil {
		return nil, err
	}
	return parseLearnedTerms(text)
}

// LiquidType's parser accepts the outermost JSON array and keeps only
// trimmed nonempty strings, including when a model wraps it in prose/fences.
func parseLearnedTerms(text string) ([]string, error) {
	open, close := strings.Index(text, "["), strings.LastIndex(text, "]")
	if open < 0 || close <= open {
		return nil, nil
	}
	var values []any
	if json.Unmarshal([]byte(text[open:close+1]), &values) != nil {
		return nil, nil
	}
	var terms []string
	for _, value := range values {
		if term, ok := value.(string); ok {
			term = strings.TrimSpace(term)
			if term != "" {
				terms = append(terms, term)
			}
		}
	}
	return terms, nil
}
