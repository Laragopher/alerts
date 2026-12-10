package alerts

import (
	"context"
	"embed"
	"html/template"
	"slices"

	"go.laravel.com/view"
)

//go:embed views
var viewFiles embed.FS

// viewFuncs returns the alerts view function, bound to the render's context.
// The framework also calls it with an empty context to learn the names.
func viewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"alerts": func(kinds ...string) (template.HTML, error) { return Container(ctx, kinds...) },
	}
}

// Container renders the request's alerts inside the "alerts::container" view.
// With kind names it renders only the alerts of those kinds. It renders
// nothing when no alert matches. Views call it as {{alerts}} or
// {{alerts "success" "error"}}. It returns [ErrNoBag] when ctx has no bag, and
// the error of an alert that cannot render.
func Container(ctx context.Context, kinds ...string) (template.HTML, error) {
	bag, err := BagFrom(ctx)
	if err != nil {
		return "", err
	}
	var rendered []template.HTML
	for _, alert := range bag.Alerts() {
		if len(kinds) > 0 && !slices.Contains(kinds, alert.Kind()) {
			continue
		}
		html, err := alert.HTML(ctx)
		if err != nil {
			return "", err
		}
		rendered = append(rendered, html)
	}
	if len(rendered) == 0 {
		return "", nil
	}
	html, err := view.Render(ctx, "alerts::container", map[string]any{"Alerts": rendered})

	return template.HTML(html), err
}
