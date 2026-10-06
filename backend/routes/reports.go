package routes

import (
	"diallog-backend/models"
	"diallog-backend/services"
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
	MaxConcurrent   int    `json:"max_concurrent"`
	AnsweredCalls   int    `json:"answered_calls"`
	AutoAnswerCalls int    `json:"auto_answer_calls"`
	NoAnswerCalls   int    `json:"no_answer_calls"`
	BusyCalls       int    `json:"busy_calls"`
	FailedCalls   int    `json:"failed_calls"`
}

type TopItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type DispositionSummary struct {
	Answered   int `json:"answered"`
	AutoAnswer int `json:"auto_answer"`
	NoAnswer   int `json:"no_answer"`
	Busy       int `json:"busy"`
	Failed   int `json:"failed"`
}

type AnalyticsResponse struct {
	Timeline        []StatResult       `json:"timeline"`
	TopSources      []TopItem          `json:"top_sources"`
	TopDestinations []TopItem          `json:"top_destinations"`
	Disposition     DispositionSummary `json:"disposition"`
}

type Event struct {
	Time time.Time
	Diff int
}

func GetStats(c *gin.Context) {
	params := services.CallFilterParams{
		Src:            c.Query("src"),
		Dst:            c.Query("dst"),
		SrcDstOp:       c.Query("src_dst_op"),
		Disposition:    c.Query("disposition"),
		Search:         c.Query("search"),
		DateFrom:       c.Query("date_from"),
		DateTo:         c.Query("date_to"),
		HideDuplicates: c.Query("hide_duplicates") == "true",
		GlobalDateFrom: c.Query("global_date_from"),
		Timezone:       c.Query("tz"),
		GroupByLinkedid: c.Query("group_by_linkedid") == "true",
	}
	query := services.BuildFilterQuery(params)
	grouping := c.Query("grouping")
	if grouping == "" {
		grouping = "day"
	}

	var calls []models.CDR

	if err := query.Find(&calls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tz := c.Query("tz")
	if tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			for i := range calls {
				calls[i].Calldate = calls[i].Calldate.In(loc)
			}
		}
	}

	if params.GroupByLinkedid {
		grouped := make(map[string][]models.CDR)
		for _, call := range calls {
			key := call.Linkedid
			if key == "" {
				key = fmt.Sprintf("id-%d", call.ID)
			}
			grouped[key] = append(grouped[key], call)
		}

		var aggregatedCalls []models.CDR
		for _, group := range grouped {
			if len(group) == 1 {
				singleCall := group[0]
				if singleCall.Disposition == "ANSWERED" && singleCall.Dstchannel == "" {
					lastapp := strings.ToLower(singleCall.Lastapp)
					if lastapp != "hangup" && lastapp != "queue" && lastapp != "appqueue" {
						singleCall.Disposition = "AUTOANSWER"
					}
				}
				aggregatedCalls = append(aggregatedCalls, singleCall)
				continue
			}

			start := group[0].Calldate
			end := group[0].Calldate.Add(time.Duration(group[0].Duration) * time.Second)
			disposition := "NO ANSWER"
			var totalBillsec int

			// Sort group by ID
			sort.Slice(group, func(i, j int) bool {
				return group[i].ID < group[j].ID
			})

			for _, c := range group {
				if c.Calldate.Before(start) {
					start = c.Calldate
				}
				cEnd := c.Calldate.Add(time.Duration(c.Duration) * time.Second)
				if cEnd.After(end) {
					end = cEnd
				}
				
				if c.Disposition == "ANSWERED" {
					if c.Dstchannel == "" && disposition != "ANSWERED" {
						lastapp := strings.ToLower(c.Lastapp)
						if lastapp != "hangup" && lastapp != "queue" && lastapp != "appqueue" {
							disposition = "AUTOANSWER"
							totalBillsec += c.Billsec
						}
					} else if c.Dstchannel != "" {
						disposition = "ANSWERED"
						totalBillsec += c.Billsec
					}
				} else if c.Disposition == "BUSY" && disposition != "ANSWERED" && disposition != "AUTOANSWER" {
					disposition = "BUSY"
				} else if c.Disposition == "FAILED" && disposition != "ANSWERED" && disposition != "AUTOANSWER" && disposition != "BUSY" {
					disposition = "FAILED"
				}
			}

			aggCall := models.CDR{
				Calldate:    start,
				Duration:    int(end.Sub(start).Seconds()),
				Billsec:     totalBillsec,
				Disposition: disposition,
				Src:         group[0].Src,
				Dst:         group[len(group)-1].Dst,
			}
			aggregatedCalls = append(aggregatedCalls, aggCall)
		}
		calls = aggregatedCalls
	}

	groups := make(map[string]*StatResult)
	srcCounts := make(map[string]int)
	dstCounts := make(map[string]int)
	var globalDisp DispositionSummary

	for _, call := range calls {
		var groupKey string
		if grouping == "hour" {
			groupKey = call.Calldate.Format("2006-01-02 15:00")
		} else if grouping == "week" {
			year, week := call.Calldate.ISOWeek()
			groupKey = fmt.Sprintf("%04d-W%02d", year, week)
		} else if grouping == "month" {
			groupKey = call.Calldate.Format("2006-01")
		} else if grouping == "year" {
			groupKey = call.Calldate.Format("2006")
		} else {
			groupKey = call.Calldate.Format("2006-01-02")
		}

		if _, exists := groups[groupKey]; !exists {
			groups[groupKey] = &StatResult{GroupLabel: groupKey}
		}

		groups[groupKey].TotalCalls++
		groups[groupKey].TotalBillsec += call.Billsec

		switch call.Disposition {
		case "ANSWERED":
			if !params.GroupByLinkedid && call.Dstchannel == "" {
				groups[groupKey].AutoAnswerCalls++
				globalDisp.AutoAnswer++
			} else {
				groups[groupKey].AnsweredCalls++
				globalDisp.Answered++
			}
		case "AUTOANSWER":
			groups[groupKey].AutoAnswerCalls++
			globalDisp.AutoAnswer++
		case "NO ANSWER":
			groups[groupKey].NoAnswerCalls++
			globalDisp.NoAnswer++
		case "BUSY":
			groups[groupKey].BusyCalls++
			globalDisp.Busy++
		case "FAILED":
			groups[groupKey].FailedCalls++
			globalDisp.Failed++
		}

		if call.Src != "" {
			srcCounts[call.Src]++
		}
		if call.Dst != "" {
			dstCounts[call.Dst]++
		}
	}


	eventsByGroup := make(map[string][]Event)
	for _, call := range calls {
		var groupKey string
		if grouping == "hour" {
			groupKey = call.Calldate.Format("2006-01-02 15:00")
		} else if grouping == "week" {
			year, week := call.Calldate.ISOWeek()
			groupKey = fmt.Sprintf("%04d-W%02d", year, week)
		} else if grouping == "month" {
			groupKey = call.Calldate.Format("2006-01")
		} else if grouping == "year" {
			groupKey = call.Calldate.Format("2006")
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

	var topSources []TopItem
	for k, v := range srcCounts {
		topSources = append(topSources, TopItem{Name: k, Count: v})
	}
	sort.Slice(topSources, func(i, j int) bool {
		return topSources[i].Count > topSources[j].Count
	})
	if len(topSources) > 10 {
		topSources = topSources[:10]
	}

	var topDestinations []TopItem
	for k, v := range dstCounts {
		topDestinations = append(topDestinations, TopItem{Name: k, Count: v})
	}
	sort.Slice(topDestinations, func(i, j int) bool {
		return topDestinations[i].Count > topDestinations[j].Count
	})
	if len(topDestinations) > 10 {
		topDestinations = topDestinations[:10]
	}

	c.JSON(http.StatusOK, AnalyticsResponse{
		Timeline:        results,
		TopSources:      topSources,
		TopDestinations: topDestinations,
		Disposition:     globalDisp,
	})
}

func ExportCSV(c *gin.Context) {
	params := services.CallFilterParams{
		Src:            c.Query("src"),
		Dst:            c.Query("dst"),
		SrcDstOp:       c.Query("src_dst_op"),
		Disposition:    c.Query("disposition"),
		Search:         c.Query("search"),
		DateFrom:       c.Query("date_from"),
		DateTo:         c.Query("date_to"),
		HideDuplicates: c.Query("hide_duplicates") == "true",
		GlobalDateFrom: c.Query("global_date_from"),
	}
	query := services.BuildFilterQuery(params)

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
