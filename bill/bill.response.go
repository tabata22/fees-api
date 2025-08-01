package bill

type CreateBillResponse struct {
	Id string `json:"id"`
}

type BaseResponse struct {
	Bills []Bill `json:"bills"`
}
