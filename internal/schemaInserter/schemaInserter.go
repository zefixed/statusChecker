package schemaInserter

import "strings"

func Insert(urls []string) []string {
	for i := 0; i < len(urls); i++ {
		if !strings.HasPrefix(urls[i], "http://") && !strings.HasPrefix(urls[i], "https://") {
			urls[i] = "https://" + urls[i]
		}
	}

	return urls
}
