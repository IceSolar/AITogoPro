from typing import Optional
from attrs import define, field
from .models import (
    DtoGetAllPostsResp,
    DtoCreateOrUpdatePostRep,
    DtoMessageResponse,
    DtoDetailPostResp,
)
from aomaker.core.api_object import BaseAPIObject as BaseAPI
from aomaker.core.router import router

__ALL__ = [
    "ListAllTweetsAPI",
    "CreateANewTweetAPI",
    "LikeOrUnlikeATweetAPI",
    "DeleteATweetAPI",
    "GetTweetDetailAPI",
    "UpdateATweetAPI",
]


@define(kw_only=True)
@router.get("/tweets/")
class ListAllTweetsAPI(BaseAPI[DtoGetAllPostsResp]):
    """Get a paginated list of all tweets (no auth required)"""

    @define
    class QueryParams:
        page: Optional[int] = field(default=1, metadata={"description": "Page number"})
        limit: Optional[int] = field(
            default=5, metadata={"description": "Items per page"}
        )

    query_params: QueryParams = field(factory=QueryParams)
    response: Optional[DtoGetAllPostsResp] = field(default=DtoGetAllPostsResp)
    endpoint_id: Optional[str] = field(default="list_all_tweets")


@define(kw_only=True)
@router.post("/tweets/")
class CreateANewTweetAPI(BaseAPI[DtoCreateOrUpdatePostRep]):
    """Create a new tweet/post for the authenticated user"""

    @define
    class RequestBodyModel:
        content: str = field()
        title: str = field()

    request_body: RequestBodyModel

    response: Optional[DtoCreateOrUpdatePostRep] = field(
        default=DtoCreateOrUpdatePostRep
    )
    endpoint_id: Optional[str] = field(default="create_a_new_tweet")


@define(kw_only=True)
@router.post("/tweets/action")
class LikeOrUnlikeATweetAPI(BaseAPI[DtoMessageResponse]):
    """Toggle like on a tweet for the authenticated user"""

    @define
    class RequestBodyModel:
        post_id: int = field()

    request_body: RequestBodyModel

    response: Optional[DtoMessageResponse] = field(default=DtoMessageResponse)
    endpoint_id: Optional[str] = field(default="like_or_unlike_a_tweet")


@define(kw_only=True)
@router.delete("/tweets/{post_id}/delete")
class DeleteATweetAPI(BaseAPI[DtoMessageResponse]):
    """Soft-delete a tweet/post owned by the authenticated user"""

    @define
    class PathParams:
        post_id: int = field(metadata={"description": "Post ID"})

    path_params: PathParams
    response: Optional[DtoMessageResponse] = field(default=DtoMessageResponse)
    endpoint_id: Optional[str] = field(default="delete_a_tweet")


@define(kw_only=True)
@router.get("/tweets/{post_id}/detail")
class GetTweetDetailAPI(BaseAPI[DtoDetailPostResp]):
    """Get a single tweet with its comments (no auth required)"""

    @define
    class PathParams:
        post_id: int = field(metadata={"description": "Post ID"})

    path_params: PathParams
    response: Optional[DtoDetailPostResp] = field(default=DtoDetailPostResp)
    endpoint_id: Optional[str] = field(default="get_tweet_detail")


@define(kw_only=True)
@router.put("/tweets/{post_id}/update")
class UpdateATweetAPI(BaseAPI[DtoCreateOrUpdatePostRep]):
    """Update an existing tweet/post owned by the authenticated user"""

    @define
    class PathParams:
        post_id: int = field(metadata={"description": "Post ID"})

    @define
    class RequestBodyModel:
        content: str = field()
        title: str = field()

    request_body: RequestBodyModel

    path_params: PathParams
    response: Optional[DtoCreateOrUpdatePostRep] = field(
        default=DtoCreateOrUpdatePostRep
    )
    endpoint_id: Optional[str] = field(default="update_a_tweet")
