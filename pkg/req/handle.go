package req

import "net/http"

func HandleBody[T any](w http.ResponseWriter, r *http.Request) (*T, error) {
	body, err := Decode[T](w, r)
	if err != nil {
		return nil, err
	}

	if err := Validate(body); err != nil {
		http.Error(w, err.Error(), http.StatusPaymentRequired)
		return nil, err
	}

	return body, nil
}
