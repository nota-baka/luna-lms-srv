package apiv1

type RespErr int

const (
	RespErrInvalidJSON RespErr = iota
	RespErrInternalFailure
	RespErrUnauthorisedOperation
	RespErrEamilTaken
	RespErrAccountNotFound
)

type PrettyRespErr struct {
	ErrTag string `json:"err_tag"`
	ErrMsg string `json:"err_msg"`
}

func (e RespErr) Pretty() PrettyRespErr {
	switch e {
	case RespErrInvalidJSON:
		return PrettyRespErr{"invalid_json", "invalid request JSON provided"}
	case RespErrInternalFailure:
		return PrettyRespErr{"inter_fail", "unexpected internal server failure"}
	case RespErrUnauthorisedOperation:
		return PrettyRespErr{"unauth_op", "unauthorised operation"}
	case RespErrEamilTaken:
		return PrettyRespErr{"email_taken", "provided email is already taken"}
	case RespErrAccountNotFound:
		return PrettyRespErr{"acc_not_found", "account not found"}
	default:
		return PrettyRespErr{"unhandled_error", "unhandled error"}
	}
}
