package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/config"
	"webhook-delivery-engine/dtos"
	apierrors "webhook-delivery-engine/errors"
	"webhook-delivery-engine/helpers"
	"webhook-delivery-engine/includes"
	"webhook-delivery-engine/models"
	"webhook-delivery-engine/services"
)

func CreateEvent(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	var input *dtos.EventRequestDTO
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	status := http.StatusBadRequest
	body := includes.APIResponseWrapper{
		Code: includes.CodeBadRequest,
	}
	if err := decoder.Decode(&input); err != nil || input == nil {
		status, body = config.RequestBodyErrorResponse(err, "Request body must be a valid JSON object with supported fields.")
	} else if err := decoder.Decode(&struct{}{}); err != io.EOF {
		status, body = config.RequestBodyErrorResponse(err, "Request body must contain exactly one JSON object.")
	} else if validationErrors := input.Validate(); len(validationErrors) > 0 {
		status = http.StatusUnprocessableEntity
		body.Code = includes.CodeValidationError
		body.Message = "Please correct the invalid fields."
		body.Errors = validationErrors
	} else {
		event, err := services.CreateEvent(request.Context(), pool, models.Event{
			Type:      input.Type,
			Reference: input.Reference,
			Data:      input.Data,
		})
		if err != nil {
			status, body = apierrors.EventErrorResponse(err)
		} else {
			status = http.StatusAccepted
			body.Success = true
			body.Code = includes.CodeAccepted
			body.Message = "Event accepted for processing."
			body.Data = dtos.EventResponse(event)
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}

func ListEvents(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	meta, validationErrors := includes.ParsePagination(request.URL.Query())
	status := http.StatusUnprocessableEntity
	body := includes.APIResponseWrapper{
		Code:    includes.CodeValidationError,
		Message: "Please correct the invalid fields.",
		Errors:  validationErrors,
	}
	if validationErrors == nil {
		events, total, err := services.ListEvents(request.Context(), pool, meta.Pagination.PageSize, meta.Pagination.Offset)
		if err == nil {
			meta, err = includes.BuildPagination(meta.Pagination.Page, meta.Pagination.PageSize, total)
		}
		if err != nil {
			status, body = apierrors.EventErrorResponse(err)
		} else {
			data := make([]dtos.EventResponseDTO, 0, len(events))
			for _, event := range events {
				data = append(data, dtos.EventResponse(event))
			}
			status = http.StatusOK
			body = includes.APIResponseWrapper{
				Success: true,
				Code:    includes.CodeRetrieved,
				Message: "Events retrieved successfully.",
				Data:    data,
				Meta:    meta,
			}
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}

func GetEvent(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	id, validationErrors := helpers.EventID(request)
	status := http.StatusUnprocessableEntity
	body := includes.APIResponseWrapper{
		Code:    includes.CodeValidationError,
		Message: "Please correct the invalid fields.",
		Errors:  validationErrors,
	}
	if validationErrors == nil {
		event, err := services.GetEvent(request.Context(), pool, id)
		if err != nil {
			status, body = apierrors.EventErrorResponse(err)
		} else {
			status = http.StatusOK
			body = includes.APIResponseWrapper{
				Success: true,
				Code:    includes.CodeRetrieved,
				Message: "Event retrieved successfully.",
				Data:    dtos.EventResponse(event),
			}
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}
