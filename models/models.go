package models

import (
	"webhook-delivery-engine/includes"
	"webhook-delivery-engine/enums"
)

type Webhook struct{
	includes.DateHistoryModelMixin
	includes.PrimaryKeyModelMixin
	URL string
	Metadata map[string]any
}

type Event struct{
	includes.DateHistoryModelMixin
	includes.PrimaryKeyModelMixin
	Code string
	Name string
}

type Delivery struct{
	includes.DateHistoryModelMixin
	includes.PrimaryKeyModelMixin
	Event Event
	Webhook Webhook
	Data map[string]any
	Status enums.DeliveryStatus
	Reference string
	Response []byte
	StatusCode uint
}

func (d *Delivery) IsValidStatusCode() bool{
	return d.StatusCode > 99 && d.StatusCode < 600 
}


func (d *Delivery) IsValidStatus() bool{
	return d.Status.IsValid()
}

func (d *Delivery) HasSuccessfulResponse() bool {
	return d.StatusCode >= 200 && d.StatusCode < 300
}