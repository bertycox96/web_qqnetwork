package services

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error"`
}

func NewSuccessResponse() Response {
	return Response{
		Success: true,
	}
}

func NewSuccessResponseWithData(data interface{}) Response {
	return Response{
		Success: true,
		Data:    data,
	}
}

func NewSuccessResponseWithEmptyData() Response {
	return Response{
		Success: true,
	}
}

func NewErrorStringResponse(err string) Response {
	return Response{
		Success: false,
		Error:   err,
	}
}

func NewErrorResponse(err error) Response {
	return Response{
		Success: false,
		Error:   err.Error(),
	}
}
