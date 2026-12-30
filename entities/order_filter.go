package entities

type AccountOrder string

const (
	AccountOrderNone  AccountOrder = ""
	AccountOrderId    AccountOrder = "id"
	AccountOrderRole  AccountOrder = "role"
	AccountOrderName  AccountOrder = "name"
	AccountOrderEmail AccountOrder = "email"
)

type AccountFilter string

const (
	AccountFilterNone  AccountFilter = ""
	AccountFilterId    AccountFilter = "id"
	AccountFilterRole  AccountFilter = "role"
	AccountFilterName  AccountFilter = "name"
	AccountFilterEmail AccountFilter = "email"
)

func StringToAccountOrder(s string) AccountOrder {
	switch AccountOrder(s) {
	case AccountOrderId:
		return AccountOrderId
	case AccountOrderRole:
		return AccountOrderRole
	case AccountOrderName:
		return AccountOrderName
	case AccountOrderEmail:
		return AccountOrderEmail
	default:
		return AccountOrderNone
	}
}

func StringToAccountFilter(s string) AccountFilter {
	switch AccountFilter(s) {
	case AccountFilterId:
		return AccountFilterId
	case AccountFilterRole:
		return AccountFilterRole
	case AccountFilterName:
		return AccountFilterName
	case AccountFilterEmail:
		return AccountFilterEmail
	default:
		return AccountFilterNone
	}
}

type AccountOrderFilterOpts struct {
	Order       AccountOrder
	OrderDesc   bool
	Filter      AccountFilter
	FilterValue string
}
