package customErrors

import "errors"

var (
	ErrRecordNotFound                    = errors.New("record not found")
	ErrDuplicatedKey                     = errors.New("duplicated key not allowed")
	ErrUserWithAuthProviderExist         = errors.New("user with the auth provider already exists")
	ErrEmailExists                       = errors.New("email exists")
	ErrAuthProviderExists                = errors.New("auth provider already exists for the email")
	ErrAuthProviderDoesNotExist          = errors.New("the auth Provider does not exist")
	ErrUserDoesNotExist                  = errors.New("user does not exist")
	ErrGeneratedTooManyResetTokens       = errors.New("generated too many reset password tokens")
	ErrPasswordResetTokenNotValid        = errors.New("password Reset Token not valid")
	ErrUnverifiedEmailAuthProvider       = errors.New("user exists but email auth provider does not")
	ErrUserIsUnverified                  = errors.New("user with that email is not verified")
	ErrUnverifiedUserAlreadyExists       = errors.New("unverified User does not exists")
	ErrGettingUnverifiedUser             = errors.New("Error occured when trying to get unverified user")
	ErrEmailAlreadyVerified              = errors.New("user has this email already verified")
	ErrTooManyVerificationCodesGenerated = errors.New("the user has generated too many verification codes of the same type")
	ErrIncorrectVerificationCode         = errors.New("the verification Code is incorrect")
	ErrResourceNotFound                  = errors.New("resource not found")
	ErrForbidden                         = errors.New("forbidden")
	ErrAlreadyExists                     = errors.New("already exists")
)

type baseErr struct {
	message string
}

func (b baseErr) Error() string {
	return b.message
}

type ValidationError struct {
	baseErr
	// originalErr contains the originalErr error causing this validation error.
	originalErr error
}

func (v ValidationError) Original() error {
	return v.originalErr
}

func NewValidationError(message string) error {
	return ValidationError{baseErr: baseErr{message: message}}
}

func NewValidationErrorWithOriginal(message string, originalErr error) error {
	return ValidationError{baseErr: baseErr{message: message}, originalErr: originalErr}
}

func IsValidationError(err error) bool {
	return errors.As(err, &ValidationError{})
}

type UnauthorizedError struct {
	baseErr
}

func NewUnauthorizedError(message string) error {
	return UnauthorizedError{baseErr: baseErr{message: message}}
}

func IsUnauthorizedError(err error) bool {
	return errors.As(err, &UnauthorizedError{})
}

type NotFoundError struct {
	baseErr
}

func NewNotFoundError(message string) error {
	return NotFoundError{baseErr: baseErr{message: message}}
}

func IsNotFoundError(err error) bool {
	return errors.As(err, &NotFoundError{})
}
