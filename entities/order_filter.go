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

type AccountOrderFilterOpts struct {
	Order       AccountOrder
	OrderValue  string
	Filter      AccountFilter
	FilterValue string
}
