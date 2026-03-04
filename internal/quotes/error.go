package quotes

type ClientError struct {
	message string
}

func NewClientError(message string) *ClientError {
	return &ClientError{message}
}

func (e *ClientError) Error() string {
	return e.message
}
