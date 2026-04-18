package models

type BaseRequest struct{}

func (r BaseRequest) Validate() error {
	return nil
}

type BaseResponse struct {
	StatusCode int `json:"-"`
}

func (r BaseResponse) GetStatusCode() int {
	return r.StatusCode
}
