package statusChecker

import (
	"fmt"
	"github.com/jedib0t/go-pretty/v6/table"
	"io"
	"net/http"
	"statusChecker/internal/flagsReader"
	"strconv"
	"sync"
)

type StatusChecker struct {
	urls map[string]*Properties
}

type Properties struct {
	statusCode int
	info       string
}

func NewStatusChecker(urls []string) *StatusChecker {
	SCurls := make(map[string]*Properties)
	for _, url := range urls {
		SCurls[url] = &Properties{
			statusCode: 0,
			info:       "",
		}
	}
	return &StatusChecker{urls: SCurls}
}

func (sc *StatusChecker) CheckStatus() {
	wg := sync.WaitGroup{}
	wg.Add(len(sc.urls))

	for url, _ := range sc.urls {
		go func() {
			defer wg.Done()
			// Simple get request to get the status
			resp, err := http.Get(url)

			// If the resource is not available, the status code is 0
			if err != nil {
				sc.urls[url].info = err.Error()
				return
			}

			// Setting the URL status code
			sc.urls[url].statusCode = resp.StatusCode
			sc.urls[url].info = http.StatusText(resp.StatusCode)
		}()
	}

	wg.Wait()
}

func (sc *StatusChecker) Output(w io.Writer, flags *flagsReader.Flags) {
	tw := table.NewWriter()
	tw.SetStyle(table.StyleRounded)
	switch flags.Verbose {
	case true:
		tw.AppendHeader(table.Row{"#", "status code", "url", "info"})
	default:
		tw.AppendHeader(table.Row{"#", "status code", "url"})
	}

	var i int64 = 1
	for url, status := range sc.urls {
		switch flags.Verbose {
		case true:
			tw.AppendRow(table.Row{
				strconv.FormatInt(i, 10),
				status.statusCode,
				url,
				status.info,
			})
		default:
			tw.AppendRow(table.Row{
				strconv.FormatInt(i, 10),
				status.statusCode,
				url,
			})
		}
		i++
	}

	_, err := w.Write([]byte(tw.Render()))
	if err != nil {
		fmt.Println(err)
	}
}
