package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// LLMHandler exposes Ask LLM endpoints.
type LLMHandler struct {
	llm service.LLMService
}

type askLLMRequest struct {
	Message string `json:"message"`
}

// Ask handles POST /api/v1/llm/ask (authentication required via middleware).
func (h LLMHandler) Ask(w http.ResponseWriter, r *http.Request) {
	if h.llm == nil {
		response.Error(w, http.StatusServiceUnavailable, "llm service not configured")
		return
	}

	message, err := decodeAskLLMRequest(r.Body)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.llm.Ask(r.Context(), message)
	if err != nil {
		writeLLMError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, response.AskLLMFromService(result))
}

func decodeAskLLMRequest(body io.Reader) (string, error) {
	var req askLLMRequest
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return "", errors.New("invalid JSON body")
	}
	if strings.TrimSpace(req.Message) == "" {
		return "", errors.New("message is required")
	}
	return req.Message, nil
}

func writeLLMError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrLLMDisabled):
		response.Error(w, http.StatusServiceUnavailable, service.ErrLLMDisabled.Error())
	case errors.Is(err, service.ErrLLMMessageRequired):
		response.Error(w, http.StatusBadRequest, service.ErrLLMMessageRequired.Error())
	case errors.Is(err, service.ErrLLMMessageTooLong):
		response.Error(w, http.StatusBadRequest, service.ErrLLMMessageTooLong.Error())
	case errors.Is(err, service.ErrLLMProviderTimeout):
		response.Error(w, http.StatusGatewayTimeout, service.ErrLLMProviderTimeout.Error())
	case errors.Is(err, service.ErrLLMProviderFailed):
		response.Error(w, http.StatusBadGateway, service.ErrLLMProviderFailed.Error())
	default:
		if strings.Contains(err.Error(), "not configured") {
			response.Error(w, http.StatusServiceUnavailable, "llm service not configured")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to process LLM request")
	}
}
