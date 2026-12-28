package handler

import (
	"encoding/csv"
	"errors"
	customError "file_reader_v1/internal/errors"
	"file_reader_v1/internal/model"
	"file_reader_v1/internal/services"
	"io"
	"net/http"

	"github.com/labstack/echo/v5"
)

func UploadFile(c *echo.Context) error {

	header, err := c.FormFile("file")
	if err != nil {
		return c.JSON(400, map[string]string{"error": "a CSV file required in the 'file' field"})
	}

	file, err := header.Open()
	if err != nil {
		return c.JSON(500, map[string]string{"error": "internal server error"})
	}

	defer file.Close()

	reader := csv.NewReader(file)

	var records []model.Record

	var row []string

	// update logic read file row by row

	rowCounter := 0
	lineCounter := 0

	for {
		lineCounter++
		row, err = reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid csv file",
			})
		}

		if rowCounter == 0 {
			IsStrutureValid := services.ValiadateStructure(row)r
			if !IsStrutureValid {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"error": "invalid header structure",
				})
			}
			rowCounter++
			continue
		}
		parsedRow, err := services.ParseRow(row, lineCounter)

		if errors.Is(err, customError.ErrInvalidColumnCount) {
			return c.JSON(http.StatusConflict, map[string]string{
				"error": "invalid column numbers",
			})
		}

		records = append(records, parsedRow)
	}

	// ------- old logic read the entire file at once 
	/*
		for _, row := range rows[0:1] {

		rows, err := reader.ReadAll()
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid csv file",
			})
		}
			IsStrutureValid := services.ValiadateStructure(row)
			if !IsStrutureValid {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"error": "invalid header structure",
				})
			}
		}

		for Counter, row = range rows[1:] {
			parsedRow, err := services.ParseRow(row)

			if errors.Is(err, customError.ErrInvalidColumnCount) {
				return c.JSON(http.StatusConflict, map[string]string{
					"error": "invalid column numbers",
				})
			}

			Counter++

			records = append(records, parsedRow)
		}
	*/

	convertedRecords := make([]Record, 0, len(records))

	for _, r := range records {

		convertedRecords = append(convertedRecords, Record{
			User:      r.User,
			Action:    r.Action,
			Size:      r.Size,
			Timestamp: r.Timestamp,
			Error:     r.Error,
			LineNumber: r.LineNumber,
		})

	}

	result, err := services.Aggregation(records)

	convertedSummary := Summary{
		TotalRecords:     result.TotalRecords,
		TotalSize:        result.TotalSize,
		TotalAction:      result.TotalAction,
		Download:         result.Download,
		Upload:           result.Upload,
		UnknownAction:    result.UnknownAction,
		OperationsByUser: result.OperationsByUser,
		TopUser:          result.TopUser,
		TopUserCount:     result.TopUserCount,
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message": "file read successfully",
		//"rows":    rows,
		"rows":    convertedRecords,
		"summery": convertedSummary,
	})

}
