package services

import "errors"

var (
	ErrEmailRequired            = errors.New("email is required")
	ErrPasswordRequired         = errors.New("password is required")
	ErrPasswordTooShort         = errors.New("password is too short")
	ErrPasswordTooLong          = errors.New("password is too long")
	ErrInvalidCredentials       = errors.New("invalid credentials")
	ErrUnauthenticated          = errors.New("unauthenticated")
	ErrRefreshTokenRace         = errors.New("refresh token race")
	ErrUsernameRequired         = errors.New("username is required")
	ErrUsernameTooLong          = errors.New("username must be 32 characters or fewer")
	ErrRegisterExistingEmail    = errors.New("email already registered")
	ErrRegisterExistingUsername = errors.New("username already used")
	ErrInvalidPlatform          = errors.New("invalid platform details")
	ErrPlatformNotFound         = errors.New("platform not found")
	ErrPlatformAlreadyOwned     = errors.New("user already owns a platform")
	ErrPlatformSlugTaken        = errors.New("platform slug already in use")
	ErrPlatformReadOnly         = errors.New("platform is read-only")
)
