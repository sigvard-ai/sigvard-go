package sigvard

// PermissionDeniedError says that the key lacks the route's scope, or its maker lacks the permission (403
// PERMISSION_DENIED).
type PermissionDeniedError struct {
	*ErrorInfo
	// Permission is the permission the route needs, as the platform named it.
	Permission string
}
