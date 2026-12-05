package models

import "time"

type Column struct {
	ID           int64     `json:"id"`
	ScreenID     int64     `json:"screen_id"`
	CollectionID *int64    `json:"collection_id"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Screen     *Screen     `json:"screen,omitzero" model:"belongs_to"`
	Collection *Collection `json:"collection,omitzero" model:"belongs_to"`
}
