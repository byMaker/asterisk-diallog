package routes

import (
	"diallog-backend/models"
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type StatResult struct {
	GroupLabel    string `json:"group_label"`
	TotalCalls    int    `json:"total_calls"`
	TotalBillsec  int    `json:"total_billsec"`
	MaxConcurrent int    `json:"max_concurrent"`
}

type Event struct {
	Time time.Time
	Diff int
}

func GetStats(c *gin.Context) {
	query := buildFilterQuery(c)
	grouping := c.Query("grouping")
	if grouping == "" {
		grouping = "day"
	}

	var calls []models.CDR

	if err := query.Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	groups := make(map[string]*StatResult)

	for _, call := range calls {
		var groupKey string
		if grouping == "hour" {
			groupKey = call.Calldate.Format("2006-01-02 15:00")
		} else {
			groupKey = call.Calldate.Format("2006-01-02")
		}

		if _, exists := groups[groupKey]; !exists {
			groups[groupKey] = &StatResult{GroupLabel: groupKey}
		}

		groups[groupKey].TotalCalls++
		groups[groupKey].TotalBillsec += call.Billsec
	}


	eventsByGroup := make(map[string][]Event)
	for _, call := range calls {
		var groupKey string
		if grouping == "hour" {
			groupKey = call.Calldate.Format("2006-01-02 15:00")
		} else {
			groupKey = call.Calldate.Format("2006-01-02")
		}

		eventsByGroup[groupKey] = append(eventsByGroup[groupKey], Event{Time: call.Calldate, Diff: 1})
		endTime := call.Calldate.Add(time.Duration(call.Duration) * time.Second)
		eventsByGroup[groupKey] = append(eventsByGroup[groupKey], Event{Time: endTime, Diff: -1})
	}

	for key, events := range eventsByGroup {
		sort.Slice(events, func(i, j int) bool {
			if events[i].Time.Equal(events[j].Time) {
				return events[i].Diff < events[j].Diff
			}
			return events[i].Time.Before(events[j].Time)
		})

		currentConcurrent := 0
		maxConcurrent := 0
		for _, e := range events {
			currentConcurrent += e.Diff
			if currentConcurrent > maxConcurrent {
				maxConcurrent = currentConcurrent
			}
		}
		groups[key].MaxConcurrent = maxConcurrent
	}

	var results []StatResult
	for _, v := range groups {
		results = append(results, *v)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].GroupLabel < results[j].GroupLabel
	})

	c.JSON(http.StatusOK, results)
}

func ExportCSV(c *gin.Context) {
	query := buildFilterQuery(c)

	var calls []models.CDR

	if err := query.Order("calldate desc").Limit(20000).Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	filename := "diallog_export"
	if dateFrom != "" || dateTo != "" {
		df := "start"
		if dateFrom != "" {
			df = strings.ReplaceAll(dateFrom, ":", "-")
			df = strings.ReplaceAll(df, " ", "_")
			df = strings.ReplaceAll(df, "T", "_")
			df = strings.ReplaceAll(df, "Z", "")
		}
		dt := "end"
		if dateTo != "" {
			dt = strings.ReplaceAll(dateTo, ":", "-")
			dt = strings.ReplaceAll(dt, " ", "_")
			dt = strings.ReplaceAll(dt, "T", "_")
			dt = strings.ReplaceAll(dt, "Z", "")
		}
		filename = fmt.Sprintf("diallog_export_%s_to_%s", df, dt)
	}
	filename += ".csv"

	c.Writer.Header().Set("Content-Type", "text/csv; charset=utf-8")
	c.Writer.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")


	c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{
		"Date", "Source", "Destination", "Duration (Total)", "Duration (Talk)", "Status", "App", "In Channel", "Out Channel", "Comment",
	})

	for _, call := range calls {
		writer.Write([]string{
			call.Calldate.Format("2006-01-02 15:04:05"),
			call.Src,
			call.Dst,
			fmt.Sprintf("%d", call.Duration),
			fmt.Sprintf("%d", call.Billsec),
			call.Disposition,
			call.Lastapp,
			call.Channel,
			call.Dstchannel,
			call.Comment,
		})
	}
	writer.Flush()
}
