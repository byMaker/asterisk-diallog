package services

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"strings"

	"gorm.io/gorm"
)

type CallFilterParams struct {
	Src            string
	Dst            string
	SrcDstOp       string
	Disposition    string
	Search         string
	DateFrom       string
	DateTo         string
	HideDuplicates bool
	GlobalDateFrom string

	Limit   int
	Page    int
	SortBy  string
	SortDir string
}

func getPatternCondition(field string, input string) (string, interface{}) {
	if strings.Contains(input, "*") || strings.Contains(input, "?") {
		pattern := strings.ReplaceAll(input, "*", "%")
		pattern = strings.ReplaceAll(pattern, "?", "_")
		return field + " LIKE ?", pattern
	}
	return field + " = ?", input
}

func BuildFilterQuery(params CallFilterParams) *gorm.DB {
	query := database.DB.Model(&models.CDR{})

	if params.Src != "" && params.Dst != "" && params.SrcDstOp == "or" {
		srcSQL, srcArg := getPatternCondition("src", params.Src)
		dstSQL, dstArg := getPatternCondition("dst", params.Dst)
		query = query.Where(database.DB.Where(srcSQL, srcArg).Or(dstSQL, dstArg))
	} else {
		if params.Src != "" {
			sql, arg := getPatternCondition("src", params.Src)
			query = query.Where(sql, arg)
		}
		if params.Dst != "" {
			sql, arg := getPatternCondition("dst", params.Dst)
			query = query.Where(sql, arg)
		}
	}
	if params.Disposition != "" {
		query = query.Where("disposition = ?", params.Disposition)
	}
	if params.DateFrom != "" {
		query = query.Where("calldate >= ?", params.DateFrom)
	}
	if params.DateTo != "" {
		query = query.Where("calldate <= ?", params.DateTo)
	}
	if params.Search != "" {
		searchTerm := "%" + params.Search + "%"
		query = query.Where("dcontext LIKE ? OR lastapp LIKE ? OR channel LIKE ? OR dstchannel LIKE ? OR remoteip LIKE ? OR comment LIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm, searchTerm)
	}

	if params.HideDuplicates {
		query = query.Where("NOT (disposition = 'NO ANSWER' AND EXISTS (SELECT 1 FROM cdr c2 WHERE c2.uniqueid = cdr.uniqueid AND c2.id != cdr.id AND c2.disposition IN ('ANSWERED', 'NORMAL_CLEARING', 'NORMAL_UNSPECIFIED')))")
	}

	if params.GlobalDateFrom != "" {
		query = query.Where("calldate >= ?", params.GlobalDateFrom)
	}

	return query
}
