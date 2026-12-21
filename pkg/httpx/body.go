package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/simakhin-dev/personal-website/pkg/response"
	"github.com/simakhin-dev/personal-website/pkg/validator"
)

type BodyHandler[T any] func(http.ResponseWriter, *http.Request, T)

func JSONBody[T any](handler BodyHandler[T]) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var body T

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&body); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		errors := validator.Validate(body)
		if len(errors) > 0 {
			response.JSON(w, http.StatusBadRequest, response.Response{
				Message: "validation failed",
				Data:    response.Data{"errors": errors},
			})
			return
		}

		handler(w, r, body)
	})
}
