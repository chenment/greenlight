package data

import "time"

// Any fields which aren’t exported won’t be included when
// encoding a struct to JSON.
type Movie struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"-"`
	Title     string    `json:"title"`
	Year      int32     `json:"year,omitempty"`
	// Note that the omitempty directive will still work on this:
	// if the Runtime field has the underlying value 0, then it will
	// be considered empty and omitted -- and the MarshalJSON() method
	// we just made won't be called at all.
	Runtime Runtime  `json:"runtime,omitempty"`
	Genres  []string `json:"genres,omitempty"`
	Version int32    `json:"version"`
}
