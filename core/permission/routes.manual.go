package permission

// KnownManualRoutes are capabilities no router file can describe (for example
// previewing unpublished content). Declare a Key const next to each entry.
var KnownManualRoutes = []Route{}

func KnownAllRoutes() []Route {
	out := make([]Route, 0, len(KnownRoutes)+len(KnownManualRoutes))
	out = append(out, KnownRoutes...)
	out = append(out, KnownManualRoutes...)
	return out
}
