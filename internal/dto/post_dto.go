package dto

type (
	CreateOrUpdatePostReq struct {
		Title   string `json:"title" validate:"required"`
		Content string `json:"content" validate:"required"`
	}
	CreateOrUpdatePostRep struct {
		ID int64 `json:"id"`
	}
)

type (
	LikeOrUnlikePostReq struct {
		PostId int64 `json:"post_id" validate:"required"`
	}
)

type (
	GetAllPostsReq struct {
		Limit int64 `param:"limit"`
		Page  int64 `param:"page"`
	}

	GetAllPostsResp struct {
		TotalPage   int64            `json:"total_page"`
		CurrentPage int64            `json:"current_page"`
		Limit       int64            `json:"limit"`
		Data        []DetailPostResp `json:"data"`
	}
)
