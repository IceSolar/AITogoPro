from __future__ import annotations

from typing import Optional, List
from attrs import define, field

__ALL__ = [
    "DtoComment",
    "DtoDetailPostResp",
    "DtoGetAllPostsResp",
    "DtoCreateOrUpdatePostRep",
    "DtoMessageResponse",
]


@define(kw_only=True)
class DtoComment:
    content: Optional[str] = field(default=None)
    created_at: Optional[str] = field(default=None)
    id: Optional[int] = field(default=None)
    like_count: Optional[int] = field(default=None)
    updated_at: Optional[str] = field(default=None)
    username: Optional[str] = field(default=None)


@define(kw_only=True)
class DtoDetailPostResp:
    comments: Optional[List[DtoComment]] = field(default=None)
    content: Optional[str] = field(default=None)
    created_at: Optional[str] = field(default=None)
    id: Optional[int] = field(default=None)
    like_count: Optional[int] = field(default=None)
    title: Optional[str] = field(default=None)
    updated_at: Optional[str] = field(default=None)
    username: Optional[str] = field(default=None)


@define(kw_only=True)
class DtoGetAllPostsResp:
    current_page: Optional[int] = field(default=None)
    data: Optional[List[DtoDetailPostResp]] = field(default=None)
    limit: Optional[int] = field(default=None)
    total_page: Optional[int] = field(default=None)


@define(kw_only=True)
class DtoCreateOrUpdatePostRep:
    id: Optional[int] = field(default=None)


@define(kw_only=True)
class DtoMessageResponse:
    message: Optional[str] = field(default=None)
