package learning

// The original Swift filters run together so all comparisons share Swift
// Character/canonical-equivalence semantics (MIT; THIRD_PARTY_NOTICES.md).
func TypedOver(term, before, after string) bool {
	return learningText("typedOver", before, after, map[string]any{"word": term}).Value
}
func ValidModelTerms(before, after string, terms []string) []string {
	terms = learningText("terms", before, after, map[string]any{"terms": terms}).Terms
	if len(terms) == 0 {
		return nil
	}
	return terms
}
