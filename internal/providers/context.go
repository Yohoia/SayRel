package providers

// FocusedApp mirrors the focusedApp fields used by referenceContext.
type FocusedApp struct {
	AppName     string
	BundleID    string
	WindowTitle string
	WebTitle    string
	WebDomain   string
}

// FocusedInput mirrors the focusedInput fields used by referenceContext.
type FocusedInput struct {
	Role         string
	SelectedText string
	ValuePreview string
	IsSecure     bool
}

// ContextSnapshot mirrors the subset of AudioContextSnapshot the provider
// layer consumes.
type ContextSnapshot struct {
	FocusedApp    *FocusedApp
	FocusedInput  *FocusedInput
	VisibleText   string
	ScreenContent string
}

// referenceContext mirrors referenceContext: flatten the snapshot into a
// string map, scrubbing secure fields.
func referenceContext(ctx *ContextSnapshot) map[string]string {
	if ctx == nil {
		return nil
	}
	secure := ctx.FocusedInput != nil && ctx.FocusedInput.IsSecure
	fields := map[string]string{}
	if ctx.FocusedApp != nil {
		fields["app"] = ctx.FocusedApp.AppName
		fields["bundle_id"] = ctx.FocusedApp.BundleID
		fields["window"] = ctx.FocusedApp.WindowTitle
		fields["web_title"] = ctx.FocusedApp.WebTitle
		fields["web_domain"] = ctx.FocusedApp.WebDomain
	}
	if ctx.FocusedInput != nil {
		fields["input_role"] = ctx.FocusedInput.Role
		if !secure {
			fields["selected_text"] = ctx.FocusedInput.SelectedText
			fields["input_preview"] = ctx.FocusedInput.ValuePreview
		}
	}
	if !secure {
		fields["visible_text"] = ctx.VisibleText
		fields["screen_content"] = ctx.ScreenContent
	}
	out := map[string]string{}
	for k, v := range fields {
		if v != "" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
