package handler

import "time"

type Record struct {
	User       string    `json:"user"`
	Action     string    `json:"action"`
	Size       int64     `json:"size"`
	Timestamp  time.Time `json:"timestamp"`
	Error      []string  `json:"error"`
	LineNumber int    `json:"lineNumber"`
}

type Summary struct {
	TotalRecords     int            `json:"totalRecords"`
	TotalSize        int64          `json:"totalSize"`
	TotalAction      int            `json:"totalAction"`
	Download         int            `json:"download"`
	Upload           int            `json:"upload"`
	UnknownAction    int            `json:"unknownAction"`
	OperationsByUser map[string]int `json:"operationsByUser"`
	TopUser          string         `json:"topUser"`
	TopUserCount     int            `json:"topUserCount"`
}
