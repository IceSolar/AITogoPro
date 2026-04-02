from __future__ import annotations

from typing import Optional
from attrs import define, field

__ALL__ = ["DtoLoginResponse", "DtoRefreshTokenResponse", "DtoRegisterResponse"]


@define(kw_only=True)
class DtoLoginResponse:
    refresh_token: Optional[str] = field(default=None)
    token: Optional[str] = field(default=None)


@define(kw_only=True)
class DtoRefreshTokenResponse:
    refresh_token: Optional[str] = field(default=None)
    token: Optional[str] = field(default=None)


@define(kw_only=True)
class DtoRegisterResponse:
    id: Optional[int] = field(default=None)
