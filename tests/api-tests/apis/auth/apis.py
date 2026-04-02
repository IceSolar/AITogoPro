from typing import Optional
from attrs import define, field
from .models import DtoLoginResponse, DtoRefreshTokenResponse, DtoRegisterResponse
from aomaker.core.api_object import BaseAPIObject as BaseAPI
from aomaker.core.router import router

__ALL__ = ["UserLoginAPI", "RefreshAccessTokenAPI", "RegisterANewUserAPI"]


@define(kw_only=True)
@router.post("/auth/login")
class UserLoginAPI(BaseAPI[DtoLoginResponse]):
    """Authenticate with email and password, returns JWT and refresh token"""

    @define
    class RequestBodyModel:
        email: str = field()
        password: str = field()

    request_body: RequestBodyModel

    response: Optional[DtoLoginResponse] = field(default=DtoLoginResponse)
    endpoint_id: Optional[str] = field(default="user_login")


@define(kw_only=True)
@router.post("/auth/refresh")
class RefreshAccessTokenAPI(BaseAPI[DtoRefreshTokenResponse]):
    """Exchange a valid refresh token for a new JWT and refresh token"""

    @define
    class RequestBodyModel:
        refresh_token: str = field()

    request_body: RequestBodyModel

    response: Optional[DtoRefreshTokenResponse] = field(default=DtoRefreshTokenResponse)
    endpoint_id: Optional[str] = field(default="refresh_access_token")


@define(kw_only=True)
@router.post("/auth/register")
class RegisterANewUserAPI(BaseAPI[DtoRegisterResponse]):
    """Create a new user account with email, username and password"""

    @define
    class RequestBodyModel:
        email: str = field()
        password: str = field(
            metadata={"jsonschema": {"minLength": 6, "maxLength": 100}}
        )
        password_confirm: str = field(
            metadata={"jsonschema": {"minLength": 6, "maxLength": 100}}
        )
        username: str = field(metadata={"jsonschema": {"minLength": 3}})

    request_body: RequestBodyModel

    response: Optional[DtoRegisterResponse] = field(default=DtoRegisterResponse)
    endpoint_id: Optional[str] = field(default="register_a_new_user")
