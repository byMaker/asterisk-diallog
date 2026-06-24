package routes

import (
	"diallog-backend/models"
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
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
	grouping := c.Query("grouping") // "day" or "hour"
	if grouping == "" {
		grouping = "day"
	}

	var calls []models.CDR
	// Fetch matching records. Avoid limiting to 100 so charts reflect entire dataset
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

	// Calculate Max Concurrent Calls per group using sweep-line algorithm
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
				return events[i].Diff < events[j].Diff // Process ends (-1) before starts (+1)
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
	// Limit to 20,000 to avoid out-of-memory on extreme un-filtered datasets
	if err := query.Order("calldate desc").Limit(20000).Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/csv; charset=utf-8")
	c.Writer.Header().Set("Content-Disposition", "attachment;filename=calls_export.csv")

	// Add UTF-8 BOM so Excel opens it automatically with correct encoding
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
