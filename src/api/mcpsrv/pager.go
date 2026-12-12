package mcpsrv

import (
	"context"
	"strconv"
	"time"
)

// pageSize is how many items each in-process API call loads while paging back to a start date.
const pageSize = 50

// pageBack loads a list the API gives newest first, a page at a time through its n and offset
// query, and keeps the items whose time is from from to to. It stops at the first item older
// than from.
func pageBack[T any](
	ctx context.Context,
	s *Server,
	path string,
	from, to time.Time,
	when func(T) time.Time,
) ([]T, error) {

	var out []T

	for offset := 0; ; offset += pageSize {

		var page []T
		query := "?n=" + strconv.Itoa(pageSize) + "&offset=" + strconv.Itoa(offset)
		if err := s.callAPI(ctx, "GET", path+query, nil, &page); err != nil {
			return nil, err
		}

		for _, item := range page {
			t := when(item)
			if t.Before(from) {
				return out, nil
			}
			if !t.After(to) {
				out = append(out, item)
			}
		}

		if len(page) < pageSize {
			return out, nil
		}
	}
}
