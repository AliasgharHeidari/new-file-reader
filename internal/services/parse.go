package services

import (
	customError "file_reader_v1/internal/errors"
	"file_reader_v1/internal/model"
	"strconv"
	"strings"
	"time"
)

func ParseRow(row []string, line int) (model.Record, error) {
	if len(row) != 4 {
		return model.Record{}, customError.ErrInvalidColumnCount
	}

	user := strings.TrimSpace(row[0])
	action := strings.TrimSpace(row[1])
	sizeRaw := strings.TrimSpace(row[2])
	timestampRaw := strings.TrimSpace(row[3])

	size, err := strconv.ParseInt(sizeRaw, 10, 64)

	var records model.Record

	if err != nil {
		records.Error = append(records.Error, err.Error())
	}

	timestamp, err2 := time.Parse(time.RFC3339, timestampRaw)

	if err2 != nil {
		records.Error = append(records.Error, err2.Error())
	}

	if err != nil || err2 != nil {
		return model.Record{
			User:       user,
			Action:     action,
			Size:       size,
			Timestamp:  timestamp,
			Error:      records.Error,
			LineNumber: line,
		}, nil
	}
	return model.Record{
		User:       user,
		Action:     action,
		Size:       size,
		Timestamp:  timestamp,
		Error:      []string{"no error occurred"},
		LineNumber: line,
	}, nil

}

func ValiadateStructure(header []string) bool {
	user := strings.TrimSpace(header[0])
	action := strings.TrimSpace(header[1])
	sizeRaw := strings.TrimSpace(header[2])
	timestampRaw := strings.TrimSpace(header[3])

	if user != "user_id" || action != "action" || sizeRaw != "file_size" || timestampRaw != "timestamp" {
		return false
	}

	return true
}
