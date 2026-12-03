package enums

type DeliveryStatus string

const (
    DeliveryProcessing DeliveryStatus = "PROCESSING"
    DeliverySuccessful DeliveryStatus = "SUCCESSFUL"
    DeliveryFailed     DeliveryStatus = "FAILED"
)

func (s DeliveryStatus) IsValid() bool {
	switch s {
	case DeliveryProcessing, DeliverySuccessful, DeliveryFailed:
		return true
	default:
		return false
	}
}