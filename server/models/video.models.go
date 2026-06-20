package models

import "time"

type Video struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Title       string    `json:"title" bson:"title"`
	Description string    `json:"description" bson:"description"`
	FilePath    string    `json:"filePath" bson:"file_path"`
	UploadedAt  time.Time `json:"uploadedAt" bson:"uploaded_at"`
}
