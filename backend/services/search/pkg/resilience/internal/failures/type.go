package failures

type IErrType interface {
	isErrorType()
}

type ErrType int

func (e ErrType) isErrorType() {}

const (
	ErrTypeNoError ErrType = iota
	ErrTypeAuth
	ErrTypeForbidden
	ErrTypeRateLimited
	ErrTypeUnavailable
	ErrTypeCircuitBreakerOpen
	ErrTypeClient4xx
	ErrTypeOther
)
