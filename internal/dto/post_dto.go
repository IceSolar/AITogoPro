package dto

type (
	// CreateOrUpdatePostReq represents the payload for creating or updating a tweet
	CreateOrUpdatePostReq struct {
		Title   string `json:"title" validate:"required"`
		Content string `json:"content" validate:"required"`
	}
	// CreateOrUpdatePostRep represents the result of creating or updating a tweet
	CreateOrUpdatePostRep struct {
		ID int64 `json:"id"`
	}
)

type (
	// LikeOrUnlikePostReq represents the payload for liking/unliking a tweet
	LikeOrUnlikePostReq struct {
		PostId int64 `json:"post_id" validate:"required"`
	}
)

type (
	// GetAllPostsReq represents pagination query parameters
	GetAllPostsReq struct {
		Limit int64 `param:"limit"`
		Page  int64 `param:"page"`
	}

	// GetAllPostsResp represents a paginated list of tweets
	GetAllPostsResp struct {
		TotalPage   int64            `json:"total_page"`
		CurrentPage int64            `json:"current_page"`
		Limit       int64            `json:"limit"`
		Data        []DetailPostResp `json:"data"`
	}
)
