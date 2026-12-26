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

func CreateWebhook(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	var input *dtos.WebhookRequestDTO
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
		webhook, err := services.CreateWebhook(request.Context(), pool, models.Webhook{
			URL:      input.URL,
			Metadata: input.Metadata,
			IsActive: *input.IsActive,
		})
		if err != nil {
			status, body = apierrors.WebhookErrorResponse(err)
		} else {
			status = http.StatusCreated
			body.Success = true
			body.Code = includes.CodeCreated
			body.Message = "Webhook created successfully."
			body.Data = dtos.WebhookResponse(webhook)
		}
	}

	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}

func ListWebhooks(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	meta, validationErrors := includes.ParsePagination(request.URL.Query())
	status := http.StatusUnprocessableEntity
	body := includes.APIResponseWrapper{
		Code:    includes.CodeValidationError,
		Message: "Please correct the invalid fields.",
		Errors:  validationErrors,
	}
	if validationErrors == nil {
		webhooks, total, err := services.ListWebhooks(request.Context(), pool, meta.Pagination.PageSize, meta.Pagination.Offset)
		if err == nil {
			meta, err = includes.BuildPagination(meta.Pagination.Page, meta.Pagination.PageSize, total)
		}
		if err != nil {
			status, body = apierrors.WebhookErrorResponse(err)
		} else {
			data := make([]dtos.WebhookResponseDTO, 0, len(webhooks))
			for _, webhook := range webhooks {
				data = append(data, dtos.WebhookResponse(webhook))
			}
			status = http.StatusOK
			body = includes.APIResponseWrapper{
				Success: true,
				Code:    includes.CodeRetrieved,
				Message: "Webhooks retrieved successfully.",
				Data:    data,
				Meta:    meta,
			}
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}

func GetWebhook(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	id, validationErrors := helpers.WebhookID(request)
	status := http.StatusUnprocessableEntity
	body := includes.APIResponseWrapper{
		Code:    includes.CodeValidationError,
		Message: "Please correct the invalid fields.",
		Errors:  validationErrors,
	}
	if validationErrors == nil {
		webhook, err := services.GetWebhook(request.Context(), pool, id)
		if err != nil {
			status, body = apierrors.WebhookErrorResponse(err)
		} else {
			status = http.StatusOK
			body = includes.APIResponseWrapper{
				Success: true,
				Code:    includes.CodeRetrieved,
				Message: "Webhook retrieved successfully.",
				Data:    dtos.WebhookResponse(webhook),
			}
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}

func UpdateWebhook(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	id, validationErrors := helpers.WebhookID(request)
	status := http.StatusUnprocessableEntity
	body := includes.APIResponseWrapper{
		Code:    includes.CodeValidationError,
		Message: "Please correct the invalid fields.",
		Errors:  validationErrors,
	}
	if validationErrors == nil {
		var input *dtos.WebhookUpdateDTO
		decoder := json.NewDecoder(request.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil || input == nil {
			status, body = config.RequestBodyErrorResponse(err, "Request body must be a valid JSON object with supported fields. Only metadata and is_active can be updated.")
		} else if err := decoder.Decode(&struct{}{}); err != io.EOF {
			status, body = config.RequestBodyErrorResponse(err, "Request body must contain exactly one JSON object.")
		} else if validationErrors := input.Validate(); len(validationErrors) > 0 {
			body.Errors = validationErrors
		} else {
			webhook, err := services.UpdateWebhook(request.Context(), pool, id, input.Metadata, input.IsActive)
			if err != nil {
				status, body = apierrors.WebhookErrorResponse(err)
			} else {
				status = http.StatusOK
				body = includes.APIResponseWrapper{
					Success: true,
					Code:    includes.CodeUpdated,
					Message: "Webhook updated successfully.",
					Data:    dtos.WebhookResponse(webhook),
				}
			}
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}

func DeleteWebhook(response http.ResponseWriter, request *http.Request, pool *pgxpool.Pool) {
	id, validationErrors := helpers.WebhookID(request)
	status := http.StatusUnprocessableEntity
	body := includes.APIResponseWrapper{
		Code:    includes.CodeValidationError,
		Message: "Please correct the invalid fields.",
		Errors:  validationErrors,
	}
	if validationErrors == nil {
		if err := services.DeleteWebhook(request.Context(), pool, id); err != nil {
			status, body = apierrors.WebhookErrorResponse(err)
		} else {
			response.WriteHeader(http.StatusNoContent)
			return
		}
	}
	if err := includes.EncodeResponse(response, status, body); err != nil {
		slog.Error("Failed to send response", "error", err)
	}
}
