package model

import "fmt"

// LinkAlreadyExistError возвращается при попытке сократить URL, который уже есть в хранилище.
// ShortedLink содержит существующий короткий идентификатор.
type LinkAlreadyExistError struct {
	Err         error
	ShortedLink string
}

// NewLinkAlreadyExistError создаёт LinkAlreadyExistError для заданного короткого идентификатора.
func NewLinkAlreadyExistError(shortedLink string) error {
	return &LinkAlreadyExistError{
		ShortedLink: shortedLink,
		Err:         fmt.Errorf("record already exist (shorted_link = %s)", shortedLink),
	}
}

// Error реализует интерфейс error.
func (err *LinkAlreadyExistError) Error() string {
	return err.Err.Error()
}

// LinkDeletedError возвращается, когда запрошенная короткая ссылка была мягко удалена.
type LinkDeletedError struct {
	ShortedLink string
}

// NewLinkDeletedError создаёт LinkDeletedError для заданного короткого идентификатора.
func NewLinkDeletedError(shortedLink string) error {
	return &LinkDeletedError{ShortedLink: shortedLink}
}

// Error реализует интерфейс error.
func (err *LinkDeletedError) Error() string {
	return fmt.Sprintf("link is deleted (shorted_link = %s)", err.ShortedLink)
}
