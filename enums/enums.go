package enums

type EventStatus string

const (
    EventPending    EventStatus = "PENDING"
    EventProcessing EventStatus = "PROCESSING"
    EventProcessed  EventStatus = "PROCESSED"
    EventFailed     EventStatus = "FAILED"
)

func (s EventStatus) IsValid() bool {
    switch s {
    case EventPending, EventProcessing,
        EventProcessed, EventFailed:
        return true
    default:
        return false
    }
}

type DeliveryStatus string

const (
    DeliveryPending    DeliveryStatus = "PENDING"
    DeliveryProcessing DeliveryStatus = "PROCESSING"
    DeliverySuccessful DeliveryStatus = "SUCCESSFUL"
    DeliveryFailed     DeliveryStatus = "FAILED"
)

func (s DeliveryStatus) IsValid() bool {
    switch s {
    case DeliveryPending, DeliveryProcessing,
        DeliverySuccessful, DeliveryFailed:
        return true
    default:
        return false
    }
}