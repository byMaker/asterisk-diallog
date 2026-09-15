package services

import (
	"diallog-backend/database"
	"diallog-backend/models"
	"strings"
	"time"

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
	Timezone string
	GroupByLinkedid bool
}

func getPatternCondition(fields []string, input string) (string, []interface{}) {
	var sqlParts []string
	var args []interface{}
	
	pattern := input
	isLike := false
	isNegated := false

	if strings.HasPrefix(input, "!") {
		isNegated = true
		pattern = strings.TrimPrefix(input, "!")
	}

	if strings.Contains(pattern, "*") || strings.Contains(pattern, "?") {
		pattern = strings.ReplaceAll(pattern, "*", "%")
		pattern = strings.ReplaceAll(pattern, "?", "_")
		isLike = true
	}

	for _, field := range fields {
		if isNegated {
			if isLike {
				sqlParts = append(sqlParts, field+" NOT LIKE ?")
			} else {
				sqlParts = append(sqlParts, field+" != ?")
			}
		} else {
			if isLike {
				sqlParts = append(sqlParts, field+" LIKE ?")
			} else {
				sqlParts = append(sqlParts, field+" = ?")
			}
		}
		args = append(args, pattern)
	}
	
	joiner := " OR "
	if isNegated {
		joiner = " AND "
	}

	return "(" + strings.Join(sqlParts, joiner) + ")", args
}

func BuildFilterQuery(params CallFilterParams) *gorm.DB {
	query := database.DB.Model(&models.CDR{})

	if params.Src != "" && params.Dst != "" && params.SrcDstOp == "or" {
		srcSQL, srcArgs := getPatternCondition([]string{"src", "channel"}, params.Src)
		dstSQL, dstArgs := getPatternCondition([]string{"dst", "dstchannel"}, params.Dst)
		
		allArgs := append([]interface{}{}, srcArgs...)
		allArgs = append(allArgs, dstArgs...)
		query = query.Where(srcSQL+" OR "+dstSQL, allArgs...)
	} else {
		if params.Src != "" {
			sql, args := getPatternCondition([]string{"src", "channel"}, params.Src)
			query = query.Where(sql, args...)
		}
		if params.Dst != "" {
			sql, args := getPatternCondition([]string{"dst", "dstchannel"}, params.Dst)
			query = query.Where(sql, args...)
		}
	}
	if params.Disposition != "" {
		statuses := strings.Split(params.Disposition, ",")
		var conditions []string
		var args []interface{}

		for _, status := range statuses {
			status = strings.TrimSpace(status)
			if status == "AUTOANSWER" {
				if params.GroupByLinkedid {
					conditions = append(conditions, "(disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue') AND linkedid NOT IN (SELECT linkedid FROM cdr c2 WHERE c2.linkedid != '' AND c2.disposition = 'ANSWERED' AND c2.dstchannel != ''))")
				} else {
					conditions = append(conditions, "(disposition = 'ANSWERED' AND (dstchannel = '' OR dstchannel IS NULL) AND LOWER(lastapp) NOT IN ('hangup', 'queue', 'appqueue'))")
				}
			} else if status == "ANSWERED" {
				conditions = append(conditions, "(disposition = 'ANSWERED' AND dstchannel != '')")
			} else if status != "" {
				if params.GroupByLinkedid {
					if status == "BUSY" {
						conditions = append(conditions, "(disposition = 'BUSY' AND linkedid NOT IN (SELECT linkedid FROM cdr c2 WHERE c2.linkedid != '' AND c2.disposition = 'ANSWERED'))")
					} else if status == "FAILED" {
						conditions = append(conditions, "(disposition = 'FAILED' AND linkedid NOT IN (SELECT linkedid FROM cdr c2 WHERE c2.linkedid != '' AND c2.disposition IN ('ANSWERED', 'BUSY')))")
					} else if status == "NO ANSWER" {
						conditions = append(conditions, "(disposition = 'NO ANSWER' AND linkedid NOT IN (SELECT linkedid FROM cdr c2 WHERE c2.linkedid != '' AND c2.disposition IN ('ANSWERED', 'BUSY', 'FAILED')))")
					} else {
						conditions = append(conditions, "disposition = ?")
						args = append(args, status)
					}
				} else {
					conditions = append(conditions, "disposition = ?")
					args = append(args, status)
				}
			}
		}

		if len(conditions) > 0 {
			query = query.Where("("+strings.Join(conditions, " OR ")+")", args...)
		}
	}
	if params.DateFrom != "" {
		if params.Timezone != "" {
			if loc, err := time.LoadLocation(params.Timezone); err == nil {
				if parsedTime, err := time.ParseInLocation("2006-01-02T15:04:05", params.DateFrom, loc); err == nil {
					query = query.Where("calldate >= ?", parsedTime)
				} else {
					query = query.Where("calldate >= ?", params.DateFrom)
				}
			} else {
				query = query.Where("calldate >= ?", params.DateFrom)
			}
		} else {
			query = query.Where("calldate >= ?", params.DateFrom)
		}
	}
	if params.DateTo != "" {
		if params.Timezone != "" {
			if loc, err := time.LoadLocation(params.Timezone); err == nil {
				if parsedTime, err := time.ParseInLocation("2006-01-02T15:04:05", params.DateTo, loc); err == nil {
					query = query.Where("calldate <= ?", parsedTime)
				} else {
					query = query.Where("calldate <= ?", params.DateTo)
				}
			} else {
				query = query.Where("calldate <= ?", params.DateTo)
			}
		} else {
			query = query.Where("calldate <= ?", params.DateTo)
		}
	}
	if params.Search != "" {
		if strings.HasPrefix(params.Search, "!") {
			searchTerm := "%" + strings.TrimPrefix(params.Search, "!") + "%"
			query = query.Where("dcontext NOT LIKE ? AND lastapp NOT LIKE ? AND remoteip NOT LIKE ? AND (comment NOT LIKE ? OR comment IS NULL)",
				searchTerm, searchTerm, searchTerm, searchTerm)
		} else {
			searchTerm := "%" + params.Search + "%"
			query = query.Where("dcontext LIKE ? OR lastapp LIKE ? OR remoteip LIKE ? OR comment LIKE ?",
				searchTerm, searchTerm, searchTerm, searchTerm)
		}
	}

	if params.HideDuplicates {
		query = query.Where("NOT (disposition = 'NO ANSWER' AND EXISTS (SELECT 1 FROM cdr c2 WHERE c2.uniqueid = cdr.uniqueid AND c2.id != cdr.id AND c2.disposition IN ('ANSWERED', 'NORMAL_CLEARING', 'NORMAL_UNSPECIFIED')))")
	}

	if params.GlobalDateFrom != "" {
		query = query.Where("calldate >= ?", params.GlobalDateFrom)
	}

	return query
}
