from typing import Optional
from attrs import define, field
from .models import DtoMessageResponse
from aomaker.core.api_object import BaseAPIObject as BaseAPI
from aomaker.core.router import router

__ALL__ = ["CreateACommentAPI", "LikeOrUnlikeACommentAPI"]


@define(kw_only=True)
@router.post("/comment/")
class CreateACommentAPI(BaseAPI[DtoMessageResponse]):
    """Add a comment to a tweet for the authenticated user"""

    @define
    class RequestBodyModel:
        content: str = field()
        post_id: int = field()

    request_body: RequestBodyModel

    response: Optional[DtoMessageResponse] = field(default=DtoMessageResponse)
    endpoint_id: Optional[str] = field(default="create_a_comment")


@define(kw_only=True)
@router.post("/comment/action")
class LikeOrUnlikeACommentAPI(BaseAPI[DtoMessageResponse]):
    """Toggle like on a comment for the authenticated user"""

    @define
    class RequestBodyModel:
        comment_id: int = field()

    request_body: RequestBodyModel

    response: Optional[DtoMessageResponse] = field(default=DtoMessageResponse)
    endpoint_id: Optional[str] = field(default="like_or_unlike_a_comment")
