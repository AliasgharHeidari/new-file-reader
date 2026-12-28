package model

import "time"

type Record struct {
	User      string
	Action    string
	Size      int64
	Timestamp time.Time
	Error     []string
	LineNumber int
}

type Summary struct {
	TotalRecords     int
	TotalSize        int64
	TotalAction      int
	Download         int
	Upload           int
	UnknownAction    int
	OperationsByUser map[string]int
	TopUser          string
	TopUserCount     int
}
