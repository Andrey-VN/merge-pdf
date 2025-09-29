package req

import (
	"encoding/json"
	"net/http"
)

func Decode[T any](w http.ResponseWriter, r *http.Request) (*T, error) {
	// bodyByte, err := io.ReadAll(r.Body)
	// if err != nil {
	// 	http.Error(w, err.Error(), http.StatusBadRequest)
	// 	return nil, err
	// }
	// defer r.Body.Close()

	// var body T
	// if err := json.Unmarshal(bodyByte, body); err != nil {
	// 	return nil, err
	// }
	// return &body, nil

	var body T
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}

	return &body, nil
}
