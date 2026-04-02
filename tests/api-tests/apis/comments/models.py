from __future__ import annotations

from typing import Optional
from attrs import define, field

__ALL__ = ["DtoMessageResponse"]


@define(kw_only=True)
class DtoMessageResponse:
    message: Optional[str] = field(default=None)
