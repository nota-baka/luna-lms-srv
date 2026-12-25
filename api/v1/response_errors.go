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
	RespErrInvalidPassword
	RespErrNoSessionToken
	RespErrNoDeviceId
	RespErrDeviceNotFound
	RespErrInvalidSessionToken
	RespErrNotAllParticipants
	RespErrInvalidQueryString
	RespErrInvalidPageRange
	RespErrCoursePastEndDate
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
	case RespErrInvalidPassword:
		return PrettyRespErr{"invalid_password", "invalid password"}
	case RespErrNoSessionToken:
		return PrettyRespErr{"no_session_token", "no session token provided in cookie"}
	case RespErrNoDeviceId:
		return PrettyRespErr{"no_device_id", "no device id provided in cookie"}
	case RespErrDeviceNotFound:
		return PrettyRespErr{"device_not_found", "device not found"}
	case RespErrInvalidSessionToken:
		return PrettyRespErr{"invalid_session_token", "invalid session token provided"}
	case RespErrNotAllParticipants:
		return PrettyRespErr{"not_all_participants", "not all provided accounts are participants or exist"}
	case RespErrInvalidQueryString:
		return PrettyRespErr{"invalid_query_string", "invalid query string"}
	case RespErrInvalidPageRange:
		return PrettyRespErr{"invalid_page_range", "invalid page range"}
	case RespErrCoursePastEndDate:
		return PrettyRespErr{"course_past_end", "course past end date"}
	default:
		return PrettyRespErr{"unhandled_error", "unhandled error"}
	}
}
