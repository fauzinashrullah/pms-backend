package errors

import (
	stderrors "errors"
	"net/http"
	"pms-be/shared/response"
)

func WriteHTTP(w http.ResponseWriter, err error) {
	var appErr *AppError

	if !stderrors.As(err, &appErr) {
		response.Fail(
			w,
			http.StatusInternalServerError,
			CodeInternalServerError,
			"Internal server error",
		)
		return
	}

	status := http.StatusInternalServerError

	switch appErr.Code {
	case CodeUnauthorized:
		status = http.StatusUnauthorized
	case CodeForbidden:
		status = http.StatusForbidden
	case CodeNotFound:
		status = http.StatusNotFound
	case CodeInvalidInput:
		status = http.StatusBadRequest
	}

	response.Fail(w, status, appErr.Code, appErr.Message)
}
