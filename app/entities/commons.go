package commonentities

type RequestLog struct {
	URL         string      `json:"url"`
	Method      string      `json:"method"`
	QueryParams interface{} `json:"query_params,omitempty"`
	Body        interface{} `json:"body,omitempty"`
	// LogTrace    interface{} `json:"log_trace,omitempty"`
	RawHeaders interface{} `json:"raw_headers,omitempty"`
}

type LogTrace map[string]interface{}

type ResponseLog struct {
	StatusCode   int         `json:"status_code"`
	ResponseTime int64       `json:"response_time"`
	Data         interface{} `json:"data,omitempty"`
}
