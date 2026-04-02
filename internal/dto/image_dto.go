package dto

type UploadImageResponse struct {
	ObjectKey string `json:"object_key"`
	Size      int64  `json:"size"`
}

type UploadImagesResponse struct {
	Total  int                   `json:"total"`
	Images []UploadImageResponse `json:"images"`
}
