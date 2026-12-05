package models

import "time"

type Item struct {
	ID           int64     `json:"id"`
	CollectionID int64     `json:"collection_id"`
	Name         string    `json:"name"`
	Active       bool      `json:"active" db:",default"`
	SortOrder    int32     `json:"sort_order" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Collection *Collection `json:"collection,omitzero" model:"belongs_to"`
}
