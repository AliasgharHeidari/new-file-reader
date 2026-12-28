package services

import "file_reader_v1/internal/model"

func Aggregation(records []model.Record) (model.Summary, error) {

	var (
		totalFileSize int64
		download      int
		upload        int
		unknown       int
		counter       int
		topUserCount  int
		topUser       string
		Summary       model.Summary
	)

	Summary.OperationsByUser = make(map[string]int)

	for _, rec := range records {

		Summary.OperationsByUser[rec.User]++

		if Summary.OperationsByUser[rec.User] > topUserCount {
			topUserCount = Summary.OperationsByUser[rec.User]
			topUser = rec.User
		}

		switch rec.Action {
		case "download":
			download++
		case "upload":
			upload++
		default:
			unknown++
		}
		counter++

		totalFileSize += rec.Size
	}

	return model.Summary{
		TotalRecords:     counter,
		TotalSize:        totalFileSize,
		TotalAction:      download + upload + unknown,
		Download:         download,
		Upload:           upload,
		UnknownAction:    unknown,
		OperationsByUser: Summary.OperationsByUser,
		TopUser:          topUser,
		TopUserCount:     topUserCount,
	}, nil

}
