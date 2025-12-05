package domain

type Response struct {
	Meta MetaType    `json:"meta"`
	Data interface{} `json:"data,omitempty"`
}

type MetaType struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Code         string        `json:"code"`
	ErrorDetails []ErrorDetail `json:"error_details,omitempty"`
	DebugMessage string        `json:"debug_message,omitempty"`
}

type ErrorDetail struct {
	Field        string `json:"field"`
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
}

type FilterParam struct {
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
	SortBy   string `form:"sort_by"`
	SortType string `form:"sort_type"`
}
