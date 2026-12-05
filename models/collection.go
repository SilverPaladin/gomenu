package models

import "time"

type Collection struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Image     *string   `json:"image"`
	ImageName *string   `json:"image_name"`
	PuffCount *string   `json:"puff_count"`
	Volume    *string   `json:"volume"`
	FontSize  *int16    `json:"font_size"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Columns []Column `json:"columns,omitzero" model:"has_many"`
	Items   []Item   `json:"items,omitzero" model:"has_many"`
}
