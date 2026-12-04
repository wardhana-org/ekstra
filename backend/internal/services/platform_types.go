package services

type CreatePlatformInput struct {
	OwnerUserID int64
	Name        string
	Slug        string
	Description string
}

type UpdatePlatformInput struct {
	OwnerUserID int64
	Name        *string
	// Nil means omitted. A pointer to an empty string clears the description.
	Description *string
	IsPublic    *bool
}
