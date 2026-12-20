package apiv1

type RespErr int

const (
	RespErrInvalidJSON RespErr = iota
	RespErrInternalFailure
	RespErrUnauthorisedOperation
	RespErrEamilTaken
	RespErrAccountNotFound
	RespErrInvalidTimeRange
	RespErrNotAllManagers
	RespErrCourseNotFound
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
		return PrettyRespErr{"internal_failure", "unexpected internal server failure"}
	case RespErrUnauthorisedOperation:
		return PrettyRespErr{"unauthotirsed_operation", "unauthorised operation"}
	case RespErrEamilTaken:
		return PrettyRespErr{"email_already_taken", "provided email is already taken"}
	case RespErrAccountNotFound:
		return PrettyRespErr{"account_not_found", "account not found"}
	case RespErrInvalidTimeRange:
		return PrettyRespErr{"invalid_time_range", "invalid time range"}
	case RespErrNotAllManagers:
		return PrettyRespErr{"not_all_managers", "not all provided accounts are managers or exist"}
	case RespErrCourseNotFound:
		return PrettyRespErr{"course_not_found", "course not found"}
	default:
		return PrettyRespErr{"unhandled_error", "unhandled error"}
	}
}
