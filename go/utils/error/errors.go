package merr

var (
	/* errors change http res code */

	ErrServerInternalError = NewErrorFactory(50001, "Server Internal Error")
	ErrDB                  = NewErrorFactory(50002, "DB Error")
	ErrAuthenticate        = NewErrorFactory(40101, "Authenticate Failed")
	ErrParams              = NewErrorFactory(40001, "Invalid Params")

	/* business error */

	ErrUserNameOrPassword = NewErrorFactory(90101, "Invalid User Name or Password")
)
